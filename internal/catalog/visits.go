package catalog

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"golang.org/x/time/rate"
)

type visit struct{ provider, shortcut string }

type visits struct {
	mu       sync.Mutex
	pending  map[visit]int64
	running  bool
	worker   sync.WaitGroup
	failed   atomic.Uint64
	warnings *rate.Limiter
}

func NewStore(db *sql.DB) Store {
	return Store{
		DB:        db,
		visits:    &visits{warnings: rate.NewLimiter(rate.Every(time.Minute), 1)},
		revisions: &revisions{tokens: make(map[string]string)},
	}
}

// WaitForVisits drains accounting after requests stop, before closing the database.
func (s Store) WaitForVisits() { s.visits.worker.Wait() }

func (s Store) VisitFailures() uint64 { return s.visits.failed.Load() }

func (s Store) count(key visit) {
	v := s.visits
	v.mu.Lock()
	if v.pending == nil {
		v.pending = make(map[visit]int64)
	}
	if len(v.pending) >= 1024 && v.pending[key] == 0 {
		v.mu.Unlock()
		v.failure(1)
		return
	}
	v.pending[key]++
	if !v.running {
		v.running = true
		v.worker.Go(s.writeVisits)
	}
	v.mu.Unlock()
}

func (v *visits) failure(n int64) {
	v.failed.Add(uint64(n))
	if v.warnings.Allow() {
		slog.Warn("Visit counts lost. Check database availability and write load.")
	}
}

// One worker coalesces bursts. Never hold the request-side lock during I/O.
func (s Store) writeVisits() {
	v := s.visits
	for {
		time.Sleep(25 * time.Millisecond)
		v.mu.Lock()
		batch := v.pending
		v.pending = nil
		v.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		err := s.transaction(ctx, "", func(tx *sql.Tx) error {
			for key, n := range batch {
				// Lock the provider first, matching the order of cascading renames.
				var uses int64
				err := tx.QueryRowContext(ctx, `UPDATE providers SET uses=uses+$1 WHERE id=$2
 AND ($3='' OR EXISTS (SELECT 1 FROM shortcuts WHERE id=$3)) RETURNING uses`, n, key.provider, key.shortcut).Scan(&uses)
				if err == sql.ErrNoRows {
					continue
				}
				if err != nil {
					return err
				}
				if key.shortcut != "" {
					err = tx.QueryRowContext(ctx, "UPDATE shortcuts SET uses=uses+$1 WHERE id=$2 RETURNING uses", n, key.shortcut).Scan(&uses)
					if err != nil {
						return err
					}
				}
			}
			return nil
		})
		cancel()
		if err != nil {
			var lost int64
			for _, n := range batch {
				lost += n
			}
			v.failure(lost)
		}
		v.mu.Lock()
		if len(v.pending) == 0 {
			v.running = false
			v.mu.Unlock()
			return
		}
		v.mu.Unlock()
	}
}
