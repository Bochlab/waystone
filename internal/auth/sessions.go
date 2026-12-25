package auth

import (
	"context"
	"log/slog"
	"sync"
	"time"

	"golang.org/x/time/rate"
)

const (
	// A week without use ends a session, so a forgotten browser does not stay
	// signed in. A week also covers a normal holiday weekend or a short trip.
	idleLifetime = 7 * 24 * time.Hour
	// Someone who uses Waystone every day signs in again once a month. This
	// limits how long a stolen cookie works, even if the thief keeps using it.
	// The cookie lives this long too. The server enforces both limits.
	maxLifetime = 30 * 24 * time.Hour
	// Recording every lookup would mean a write per redirect. Once an hour is
	// enough: a session can end at most an hour before a full week without use.
	renewEvery = time.Hour
	// Renewals in progress. A skipped one is tried again on the next request.
	maxRenewals = 64
)

// expires is the end of the current idle week and never passes ends, so every
// check only needs expires. Old rows count as signed in a week before expires.
// Keep an expired row until ends, so sign-in can say that the session ended.
var SessionMigration = []string{
	`ALTER TABLE sessions ADD COLUMN ends BIGINT NOT NULL DEFAULT 0`,
	`UPDATE sessions SET ends = expires + 23 * 86400`,
}

const sweepSessions = "DELETE FROM sessions WHERE ends <= $1"

type renewals struct {
	mu       sync.Mutex
	pending  map[string]bool
	workers  sync.WaitGroup
	warnings *rate.Limiter
}

// WaitForRenewals finishes background writes after requests stop, before closing the database.
func (s *Service) WaitForRenewals() { s.renewals.workers.Wait() }

// used records in the background that a valid session is still in use.
// The request that noticed it never waits for the write.
func (s *Service) used(token string, expires, ends int64, now time.Time) {
	next := min(now.Add(idleLifetime).Unix(), ends)
	if next-expires < int64(renewEvery.Seconds()) {
		return
	}
	r := &s.renewals
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.pending[token] || len(r.pending) >= maxRenewals {
		return
	}
	r.pending[token] = true
	r.workers.Go(func() {
		defer func() {
			r.mu.Lock()
			delete(r.pending, token)
			r.mu.Unlock()
		}()
		ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		// Only extend a row that is still valid. Signing out, suspending an
		// account or changing a password deletes it, and this must not undo that.
		_, err := s.write.ExecContext(ctx, `UPDATE sessions SET expires = $1
			WHERE digest = $2 AND expires > $3 AND expires < $1 AND ends >= $1`, next, token, now.Unix())
		if err != nil && r.warnings.Allow() {
			slog.Warn("Could not record session use. Check database availability and write load.")
		}
	})
}
