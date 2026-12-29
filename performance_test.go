package main

import (
	"crypto/rand"
	"fmt"
	"io"
	"io/fs"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"net/http/httptrace"
	"net/http/httputil"
	"net/url"
	"os"
	"os/exec"
	"runtime"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/server"
	"github.com/bochlab/waystone/internal/testdb"
)

// Exercise the real setup and visit assertions in CI without collecting timings.
func TestProfileSmoke(t *testing.T) {
	t.Setenv("WAYSTONE_PROFILE", "")
	profileEnv(t)
	profile(t, "", 10)
}

func profileEnv(t *testing.T) {
	t.Helper()
	for _, key := range []string{"SETUP_KEY", "OIDC_ISSUER", "OIDC_CLIENT_ID", "OIDC_CLIENT_SECRET", "OIDC_ADMIN_GROUP", "TRUSTED_PROXIES"} {
		t.Setenv("WAYSTONE_"+key, "")
	}
}

// TestRedirectProfile is opt-in. See docs/performance.md for the protocol.
func TestRedirectProfile(t *testing.T) {
	if os.Getenv("WAYSTONE_PROFILE") == "" {
		t.Skip("set WAYSTONE_PROFILE to run the HTTP workload")
	}
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.DiscardHandler))
	profileEnv(t)
	for _, engine := range []string{"sqlite", "postgres"} {
		for _, n := range []int{10, 100, 1000, 10000, 50000} {
			t.Run(fmt.Sprintf("%s/%d", engine, n), func(t *testing.T) {
				dsn := ""
				if engine == "postgres" {
					dsn = testdb.Postgres(t)
				}
				profile(t, dsn, n)
			})
		}
	}
}

func profile(t *testing.T, dsn string, n int) {
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	ctx := t.Context()
	db, err := catalog.Open(ctx, t.TempDir(), dsn)
	check(err)
	defer db.Close()
	accounts, err := auth.New(ctx, db.Read, db.Write, "")
	check(err)
	store := catalog.NewStore(db)
	defer store.WaitForVisits()
	assets, err := fs.Sub(frontend, "web/dist")
	check(err)
	handler, err := server.New(accounts, store, assets, &discovery.Service{}, server.Config{Metrics: os.Getenv("WAYSTONE_METRICS") == "true"})
	check(err)
	var lock sync.Mutex
	var serverTime []time.Duration
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		handler.ServeHTTP(w, r)
		elapsed := time.Since(start)
		lock.Lock()
		serverTime = append(serverTime, elapsed)
		lock.Unlock()
	}))
	defer ts.Close()
	dest := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Cache-Control", "no-store")
		io.WriteString(w, "OK")
	}))
	defer dest.Close()
	client := ts.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	res, err := client.Post(ts.URL+"/api/setup", "application/json", strings.NewReader(`{"username":"bench","anonymous":true,"password":"`+rand.Text()+`"}`))
	check(err)
	res.Body.Close()
	var cookie *http.Cookie
	for _, c := range res.Cookies() {
		if c.Name == "waystone" {
			cookie = c
		}
	}
	if res.StatusCode != 204 || cookie == nil {
		t.Fatalf("setup returned %d, session cookie present: %t", res.StatusCode, cookie != nil)
	}
	var id string
	check(db.Read.QueryRow("SELECT owner FROM auth_settings").Scan(&id))
	user := auth.User{ID: id, Admin: true}
	for _, item := range []catalog.Shortcut{
		{Keyword: "photos", URL: dest.URL + "/shared", Aliases: []string{"pics"}},
		{Keyword: "mine", URL: dest.URL + "/personal", Personal: true},
		{Keyword: "office", URL: dest.URL + "/shared"},
		{Keyword: "office", URL: dest.URL + "/override", Personal: true},
		{Keyword: "find", URL: dest.URL + "/{q}"},
	} {
		item.Name, item.Provider = item.Keyword, "go"
		_, err = store.SaveShortcut(ctx, user, "", item)
		check(err)
	}
	_, err = db.Write.Exec(`WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<$1)
 INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags)
 SELECT 'item'||n,'go','item'||n,'Service '||n,'https://example.org/'||n,'[]','Lab','["test"]' FROM seq`, n-5)
	check(err)
	_, err = db.Write.Exec(`INSERT INTO keywords(provider,keyword,scope,shortcut) SELECT 'go',keyword,'',id FROM shortcuts WHERE id LIKE 'item%'`)
	check(err)

	if os.Getenv("WAYSTONE_PROFILE") == "browser" {
		origin, err := url.Parse(ts.URL)
		check(err)
		proxy := httptest.NewTLSServer(httputil.NewSingleHostReverseProxy(origin))
		defer proxy.Close()
		cmd := exec.CommandContext(ctx, "node", "e2e/profile.mjs", ts.URL, proxy.URL, dest.URL+"/shared")
		cmd.Stdin = strings.NewReader(cookie.Value)
		cmd.Stdout, cmd.Stderr = os.Stdout, os.Stderr
		check(cmd.Run())
		return
	}

	report := func(label string, times []time.Duration) {
		slices.Sort(times)
		p := func(q int) float64 { return float64(times[(q*len(times)-1)/100]) / 1e6 }
		fmt.Printf("  %s %.4f %.4f %.4f\n", label, p(50), p(95), p(99))
	}
	smoke := os.Getenv("WAYSTONE_PROFILE") == ""
	var wantProvider, wantShortcuts int
	run := func(name, path, target string, count, workers int) {
		if smoke {
			count, workers = 1, 1
		}
		if target != "" {
			wantShortcuts += count
			// A personal hit, including an override, stays out of the shared total.
			if name != "personal" && name != "override" {
				wantProvider += count
			}
		}
		lock.Lock()
		serverTime = nil
		lock.Unlock()
		timings, ttfb := make([]time.Duration, count), make([]time.Duration, count)
		var before, after runtime.MemStats
		runtime.ReadMemStats(&before)
		stats := db.Stats()
		start := time.Now()
		var wg sync.WaitGroup
		for j := range workers {
			wg.Go(func() {
				for i := j; i < count; i += workers {
					if name == "cold" {
						client.CloseIdleConnections()
						db.Read.SetMaxIdleConns(0)
						db.Read.SetMaxIdleConns(db.Read.Stats().MaxOpenConnections)
					}
					req, err := http.NewRequest("GET", ts.URL+path, nil)
					if err != nil {
						t.Error(err)
						return
					}
					if name != "anon" {
						req.AddCookie(cookie)
					}
					var begin time.Time
					trace := &httptrace.ClientTrace{GotFirstResponseByte: func() { ttfb[i] = time.Since(begin) }}
					req = req.WithContext(httptrace.WithClientTrace(ctx, trace))
					begin = time.Now()
					res, err := client.Do(req)
					if err != nil {
						t.Error(err)
						return
					}
					_, err = io.Copy(io.Discard, res.Body)
					res.Body.Close()
					timings[i] = time.Since(begin)
					if target != "" {
						targetURL := dest.URL + target
						if res.StatusCode != 302 || res.Header.Get("Location") != targetURL || res.Header.Get("Cache-Control") != "no-store" {
							t.Error("invalid redirect", name, res.StatusCode)
							return
						}
					} else if res.StatusCode != 200 {
						t.Error("expected miss", res.StatusCode)
						return
					}
					if err != nil {
						t.Error(err)
						return
					}
				}
			})
		}
		wg.Wait()
		elapsed := time.Since(start)
		runtime.ReadMemStats(&after)
		lock.Lock()
		defer lock.Unlock()
		if len(serverTime) != count {
			t.Fatal("unexpected request count", name, len(serverTime))
		}
		if smoke {
			return
		}
		fmt.Printf("profile %s %s %d %.1f %d %.4f\n", t.Name(), name, count, float64(count)/elapsed.Seconds(), (after.TotalAlloc-before.TotalAlloc)/uint64(count), float64(db.Stats().WaitDuration-stats.WaitDuration)/1e6/float64(count))
		report("server", serverTime)
		report("ttfb", ttfb)
		report("http", timings)
	}
	const hit = "/s/go?q=photos"
	run("cold", hit, "/shared", 30, 1)
	run("warm", hit, "/shared", 500, 1)
	run("anon", hit, "/shared", 300, 1)
	run("personal", "/s/go?q=mine", "/personal", 300, 1)
	run("override", "/s/go?q=office", "/override", 300, 1)
	run("alias", "/s/go?q=pics", "/shared", 300, 1)
	run("param", "/s/go?q=find+a+%26+b", "/a%20%26%20b", 300, 1)
	run("miss", "/s/go?q=phots", "", 100, 1)
	run("suggest", "/api/resolve?provider=go&q=phots", "", 10, 1)

	withWriters := func(name string, writers int, delay time.Duration) {
		stop := make(chan struct{})
		var background sync.WaitGroup
		defer func() { close(stop); background.Wait() }()
		for j := range writers {
			background.Go(func() {
				id := fmt.Sprintf("item%d", j+1)
				for i := 0; ; i++ {
					select {
					case <-stop:
						return
					default:
					}
					if err := store.Favorite(ctx, user, id, i%2 == 0); err != nil {
						t.Error(err)
						return
					}
					if name == "mixed" {
						_, err := store.SyncDiscovered(ctx, "docker", []catalog.DiscoveredShortcut{{Key: "service", Shortcut: catalog.Shortcut{Keyword: "service", Name: "Service", URL: fmt.Sprintf("https://example.org/%d", i)}}})
						if err != nil {
							t.Error(err)
							return
						}
					}
					time.Sleep(delay)
				}
			})
		}
		run(name, hit, "/shared", 1000, 8)
	}
	if !smoke {
		withWriters("mixed", 1, 5*time.Millisecond)
	}
	if n == 10000 {
		withWriters("writes8", 8, time.Millisecond)
	}
	store.WaitForVisits()
	var provider, shortcuts int
	check(db.Read.QueryRow("SELECT uses,(SELECT sum(uses) FROM shortcuts) FROM providers WHERE id='go'").Scan(&provider, &shortcuts))
	if provider != wantProvider || shortcuts != wantShortcuts {
		t.Fatalf("provider visits %d, want %d, shortcut visits %d, want %d", provider, wantProvider, shortcuts, wantShortcuts)
	}
}
