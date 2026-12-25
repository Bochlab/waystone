package catalog

import (
	"context"
	"database/sql"
	"log/slog"
	"sync"
	"sync/atomic"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"golang.org/x/time/rate"
)

type visit struct {
	provider, shortcut string
	personal           bool
}

type visits struct {
	mu              sync.Mutex
	pending         map[visit]int64
	dropped         int64
	running         bool
	defaultUsed     bool
	defaultRecorded bool // Only the writer accesses this field.
	worker          sync.WaitGroup
	failed          atomic.Uint64
	warnings        *rate.Limiter
}

// WaitForVisits drains accounting after requests stop, before closing the database.
func (s Store) WaitForVisits() { s.visits.worker.Wait() }

func (s Store) VisitFailures() uint64 { return s.visits.failed.Load() }

func (s Store) count(key visit) {
	v := s.visits
	v.mu.Lock()
	// Protect the seeded provider before a visit can be delayed or dropped.
	if key.provider == "go" {
		v.defaultUsed = true
	}
	if v.pending == nil {
		v.pending = make(map[visit]int64)
	}
	if len(v.pending) >= 1024 && v.pending[key] == 0 {
		// Let the worker log overload. Even a warning can block on I/O.
		v.dropped++
		v.mu.Unlock()
		return
	}
	v.pending[key]++
	if !v.running {
		v.running = true
		v.worker.Go(s.writeVisits)
	}
	v.mu.Unlock()
}

// One worker coalesces bursts. Never hold the request-side lock during I/O.
func (s Store) writeVisits() {
	v := s.visits
	for {
		time.Sleep(25 * time.Millisecond)
		v.mu.Lock()
		recordDefault := v.defaultUsed && !v.defaultRecorded
		batch, lost := v.pending, v.dropped
		v.pending, v.dropped = nil, 0
		v.mu.Unlock()

		ctx, cancel := context.WithTimeout(context.Background(), time.Second)
		// A failed counter transaction must never roll back first use.
		if recordDefault {
			_, err := s.DB.Write.ExecContext(ctx, "UPDATE providers SET import_locked=TRUE WHERE id='go' AND NOT import_locked")
			v.defaultRecorded = err == nil
			if err != nil && v.warnings.Allow() {
				slog.Warn("Could not persist default provider use. Check database availability and write load.")
			}
		}
		err := s.write(ctx, func(tx *sql.Tx) error {
			for key, n := range batch {
				// Everyone sees the provider's count, so visits to personal links must
				// not change it. Still lock the provider first, matching the order of
				// cascading renames.
				shared := n
				if key.personal {
					shared = 0
				}
				var uses int64
				err := tx.QueryRowContext(ctx, "UPDATE providers SET uses=uses+$1 WHERE id=$2 RETURNING uses", shared, key.provider).Scan(&uses)
				if err == sql.ErrNoRows {
					continue
				}
				if err != nil {
					return err
				}
				if key.shortcut != "" {
					err = tx.QueryRowContext(ctx, "UPDATE shortcuts SET uses=uses+$1 WHERE id=$2 RETURNING uses", n, key.shortcut).Scan(&uses)
					if err == sql.ErrNoRows {
						// The shortcut was deleted. Undo its increment without losing the rest of the batch.
						_, err = tx.ExecContext(ctx, "UPDATE providers SET uses=uses-$1 WHERE id=$2", shared, key.provider)
					}
					if err != nil {
						return err
					}
				}
			}
			return nil
		})
		cancel()
		if err == nil {
			// Counts affect rankings but never move a directory cursor.
			s.revisions.mu.Lock()
			s.revisions.usage = ""
			s.revisions.mu.Unlock()
		} else {
			for _, n := range batch {
				lost += n
			}
		}
		if lost > 0 {
			v.failed.Add(uint64(lost))
			if v.warnings.Allow() {
				slog.Warn("Visit counts lost. Check database availability and write load.")
			}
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

type Usage struct {
	Providers map[string]int64 `json:"providers"`
	Shortcuts map[string]int64 `json:"shortcuts"`
}

// Usage reads both sets of counters in one snapshot. Omitted IDs have zero uses.
func (s Store) Usage(ctx context.Context, user auth.User) (Usage, error) {
	counts := Usage{Providers: map[string]int64{}, Shortcuts: map[string]int64{}}
	rows, err := s.DB.Read.QueryContext(ctx, `SELECT TRUE,id,uses FROM providers WHERE uses>0
 UNION ALL SELECT FALSE,id,uses FROM shortcuts WHERE uses>0 AND (owner IS NULL OR owner=$1)`, user.ID)
	if err != nil {
		return counts, err
	}
	defer rows.Close()
	for rows.Next() {
		var provider bool
		var id string
		var uses int64
		if err := rows.Scan(&provider, &id, &uses); err != nil {
			return counts, err
		}
		if provider {
			counts.Providers[id] = uses
		} else {
			counts.Shortcuts[id] = uses
		}
	}
	return counts, rows.Err()
}
