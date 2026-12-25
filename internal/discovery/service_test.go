package discovery

import (
	"context"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
)

func TestDiscoveryLifecycle(t *testing.T) {
	ctx := t.Context()
	db, err := catalog.Open(ctx, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	store := catalog.NewStore(db)
	defer store.WaitForVisits()
	var offline atomic.Bool
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if offline.Load() {
			w.WriteHeader(http.StatusServiceUnavailable)
			return
		}
		io.WriteString(w, `[{"Names":["/lab"],"Labels":{"waystone.keyword":"lab","waystone.url":"https://lab.example.com"}},
			{"Names":["/bad"],"Labels":{"waystone.keyword":"bad"}}]`)
	}))
	defer proxy.Close()
	t.Setenv("WAYSTONE_KUBERNETES_NAMESPACES", "")
	t.Setenv("WAYSTONE_KUBERNETES_RESOURCES", "")
	t.Setenv("WAYSTONE_DOCKER_URL", proxy.URL)
	s, err := New(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	if states := s.Status(true); len(states) != 1 || states[0].State != "pending" || states[0].Source != "docker" {
		t.Fatalf("unexpected status before initial sync: %+v", states)
	}
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() {
		defer close(done)
		s.Run(run)
	}()
	deadline := time.Now().Add(3 * time.Second)
	for s.Status(true)[0].State == "pending" && time.Now().Before(deadline) {
		time.Sleep(time.Millisecond)
	}
	cancel()
	<-done
	synced := s.Status(true)[0]
	if synced.State != "ok" || synced.Count != 1 || synced.Skipped != 1 || len(synced.Details) != 1 || synced.Details[0].Identifier != "bad" ||
		synced.Details[0].Reason != "Missing or invalid destination" || len(s.Status(false)[0].Details) != 0 || synced.LastSync.IsZero() {
		t.Fatalf("unexpected initial sync: %+v", synced)
	}
	check := func(active bool) {
		t.Helper()
		got, err := store.Resolve(ctx, auth.User{}, "go", "lab", false)
		if err != nil || (got.URL == "https://lab.example.com") != active {
			t.Fatalf("expected active=%v, got %v: %v", active, got, err)
		}
	}
	offline.Store(true)
	s.sync(ctx, &s.sources[0])
	failed := s.Status(true)[0]
	if failed.State != "error" || failed.Count != 1 || len(failed.Details) != 1 || failed.Details[0] != synced.Details[0] || !failed.LastSync.Equal(synced.LastSync) {
		t.Fatal("failed fetch replaced last successful status")
	}
	restarted, err := New(ctx, store)
	if err != nil {
		t.Fatal(err)
	}
	restarted.sync(ctx, &restarted.sources[0])
	if status := restarted.Status(true)[0]; status.Count != 1 || status.State != "error" || !status.LastSync.IsZero() {
		t.Fatal("offline restart lost saved shortcuts or advertised a successful sync")
	}
	check(true)
	t.Setenv("WAYSTONE_DOCKER_URL", "")
	t.Setenv("WAYSTONE_KUBERNETES_NAMESPACES", "*")
	if _, err := New(ctx, store); err == nil {
		t.Fatal("accepted wildcard namespace")
	}
	check(true)
	t.Setenv("WAYSTONE_KUBERNETES_NAMESPACES", "")
	disabled, err := New(ctx, store)
	if err != nil || len(disabled.Status(true)) != 0 {
		t.Fatalf("failed to disable discovery: %v", err)
	}
	check(false)
}

func TestSyncNowNeverOverlaps(t *testing.T) {
	ctx := t.Context()
	db, err := catalog.Open(ctx, t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	var running, polls atomic.Int32
	started, release := make(chan struct{}, 8), make(chan struct{})
	proxy := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if running.Add(1) > 1 {
			t.Error("two syncs at the same time")
		}
		defer running.Add(-1)
		polls.Add(1)
		started <- struct{}{}
		<-release
		io.WriteString(w, `[{"Names":["/lab"],"Labels":{"waystone.keyword":"lab","waystone.url":"https://lab.example.com"}}]`)
	}))
	defer proxy.Close()
	t.Setenv("WAYSTONE_KUBERNETES_NAMESPACES", "")
	t.Setenv("WAYSTONE_KUBERNETES_RESOURCES", "")
	t.Setenv("WAYSTONE_DOCKER_URL", proxy.URL)
	s, err := New(ctx, catalog.NewStore(db))
	if err != nil {
		t.Fatal(err)
	}
	run, cancel := context.WithCancel(ctx)
	done := make(chan struct{})
	go func() { defer close(done); s.Run(run) }()
	<-started // The regular sync is waiting for Docker.

	expired := make(chan time.Time, 1)
	expired <- time.Now()
	if err := s.syncAll(ctx, expired); !errors.Is(err, ErrBusy) {
		t.Fatalf("expected a busy sync, got %v", err)
	}
	left, leave := context.WithCancel(ctx)
	leave()
	if err := s.SyncNow(left); !errors.Is(err, context.Canceled) {
		t.Fatalf("a closed tab kept waiting: %v", err)
	}
	results := make(chan error, 2)
	for range 2 {
		go func() { results <- s.SyncNow(ctx) }()
	}
	close(release)
	for range 2 {
		if err := <-results; err != nil {
			t.Fatal(err)
		}
	}
	if status := s.Status(true)[0]; status.State != "ok" || status.Count != 1 || polls.Load() != 3 {
		t.Fatalf("unexpected result after %d polls: %+v", polls.Load(), status)
	}
	cancel()
	<-done
	if err := (&Service{}).SyncNow(ctx); err != nil {
		t.Fatalf("discovery is off: %v", err)
	}
}
