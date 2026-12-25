package server

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/testdb"
)

func TestLookupKeepsSession(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exerciseRenewal(t, "") })
	t.Run("PostgreSQL", func(t *testing.T) { exerciseRenewal(t, testdb.Postgres(t)) })
}

func exerciseRenewal(t *testing.T, dsn string) {
	clearAuthConfig(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	db, err := catalog.Open(t.Context(), t.TempDir(), dsn)
	check(err)
	defer db.Close()
	accounts, err := auth.New(t.Context(), db.Read, db.Write, "")
	check(err)
	store := catalog.NewStore(db)
	handler, err := New(accounts, store, fstest.MapFS{"index.html": {}}, &discovery.Service{}, Config{})
	check(err)
	defer store.WaitForVisits()
	defer accounts.WaitForRenewals()
	var cookie *http.Cookie
	call := func(method, path, body string, want int) *http.Response {
		t.Helper()
		r := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		r.Header.Set("Content-Type", "application/json")
		if cookie != nil {
			r.AddCookie(cookie)
		}
		w := httptest.NewRecorder()
		handler.ServeHTTP(w, r)
		if w.Code != want {
			t.Fatalf("%s %s: %d, want %d: %s", method, path, w.Code, want, w.Body)
		}
		return w.Result()
	}
	cookie = call("POST", "/api/setup", `{"username":"owner","password":"test-only-pass"}`, 204).Cookies()[0]
	call("POST", "/api/shortcuts", `{"keyword":"photos","name":"Photos","url":"https://photos.example.com/"}`, 200)
	expires := func() (at int64) {
		t.Helper()
		check(db.Read.QueryRow("SELECT expires FROM sessions").Scan(&at))
		return at
	}
	_, err = db.Write.Exec("UPDATE sessions SET expires=expires-86400")
	check(err)
	before := expires()

	// Another writer holds the session row. The hit must not wait for it.
	tx, err := db.Write.Begin()
	check(err)
	defer tx.Rollback()
	_, err = tx.Exec("UPDATE sessions SET user_id=user_id")
	check(err)
	start := time.Now()
	for range 3 {
		res := call("GET", "/s/go?q=photos", "", 302)
		if res.Header.Get("Location") != "https://photos.example.com/" || res.Header.Get("Cache-Control") != "no-store" || len(res.Cookies()) != 0 {
			t.Fatalf("a renewal changed the redirect: %v", res.Header)
		}
	}
	if took := time.Since(start); took > 2*time.Second {
		t.Fatalf("lookups waited %v for a write", took)
	}
	if expires() != before {
		t.Fatal("renewed inside a request")
	}
	check(tx.Rollback())
	accounts.WaitForRenewals()
	if got := expires(); got < before+86000 {
		t.Fatalf("a lookup did not count as use: %d, was %d", got, before)
	}

	_, err = db.Write.Exec("UPDATE sessions SET expires=1")
	check(err)
	if to := call("GET", "/s/go?q=photos", "", 302).Header.Get("Location"); to != "/?next=%2Fs%2Fgo%3Fq%3Dphotos" {
		t.Fatalf("an ended session led to %s", to)
	}
}
