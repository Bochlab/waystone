package server

import (
	"sync"
	"time"

	"github.com/bochlab/waystone/internal/discovery"
)

type lookups struct {
	Hits    uint64                    `json:"hits"`
	Misses  uint64                    `json:"misses"`
	Errors  uint64                    `json:"errors"`
	Latency [len(boundsMS) + 1]uint64 `json:"latency"`
}

var boundsMS = [...]int64{5, 15, 25, 30, 100}

type metrics struct {
	mu                  sync.Mutex
	navigation, preview lookups
}

func (m *metrics) start() time.Time {
	if m == nil {
		return time.Time{}
	}
	return time.Now()
}

func (m *metrics) record(start time.Time, navigate, hit, failed bool) {
	if m == nil {
		return
	}
	d := time.Since(start)
	bucket := 0
	for bucket < len(boundsMS) && d > time.Duration(boundsMS[bucket])*time.Millisecond {
		bucket++
	}
	m.mu.Lock()
	defer m.mu.Unlock()
	l := &m.preview
	if navigate {
		l = &m.navigation
	}
	switch {
	case failed:
		l.Errors++
	case hit:
		l.Hits++
	default:
		l.Misses++
	}
	l.Latency[bucket]++
}

type pressure struct {
	Limit  int   `json:"limit"`
	Open   int   `json:"open"`
	InUse  int   `json:"inUse"`
	Waits  int64 `json:"waits"`
	WaitMS int64 `json:"waitMs"`
}

type report struct {
	Navigation      lookups            `json:"navigation"`
	Preview         lookups            `json:"preview"`
	BoundsMS        []int64            `json:"boundsMs"`
	CounterFailures uint64             `json:"counterFailures"`
	Database        pressure           `json:"database"`
	Discovery       []discovery.Status `json:"discovery"`
}

func (s server) report(syncer *discovery.Service) report {
	db := s.store.DB.Stats()
	r := report{
		BoundsMS:        boundsMS[:],
		Database:        pressure{db.MaxOpenConnections, db.OpenConnections, db.InUse, db.WaitCount, db.WaitDuration.Milliseconds()},
		CounterFailures: s.store.VisitFailures(),
		Discovery:       syncer.Status(false),
	}
	s.metrics.mu.Lock()
	r.Navigation, r.Preview = s.metrics.navigation, s.metrics.preview
	s.metrics.mu.Unlock()
	return r
}
