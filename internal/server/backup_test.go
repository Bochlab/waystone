package server

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"testing"
	"testing/fstest"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
)

// Copies a database while it changes, then runs Waystone on the copy.
func TestBackupDuringWrites(t *testing.T) {
	clearAuthConfig(t)
	check := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	type call func(method, path, body string, want int) string
	open := func(dir string) (*catalog.Database, catalog.Store, call) {
		db, err := catalog.Open(t.Context(), dir, "")
		check(err)
		t.Cleanup(func() { db.Close() })
		accounts, err := auth.New(t.Context(), db.Read, db.Write, "")
		check(err)
		store := catalog.NewStore(db)
		handler, err := New(accounts, store, fstest.MapFS{"index.html": {}}, &discovery.Service{}, Config{})
		check(err)
		t.Cleanup(store.WaitForVisits)
		var cookie *http.Cookie
		return db, store, func(method, path, body string, want int) string {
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
			for _, c := range w.Result().Cookies() {
				if c.Name == "waystone" {
					cookie = c
				}
			}
			return w.Body.String() + w.Header().Get("Location")
		}
	}
	dir, target := t.TempDir(), t.TempDir()
	db, store, live := open(dir)
	const login = `{"username":"owner","password":"test-only-pass"}`
	live("POST", "/api/setup", login, 204)
	live("POST", "/api/shortcuts", `{"keyword":"photos","name":"Photos","url":"https://photos.example.com/","favorite":true}`, 200)
	for range 3 {
		live("GET", "/s/go?q=photos", "", 302)
	}
	store.WaitForVisits()
	_, err := db.Write.Exec(`CREATE TABLE pairs (n INTEGER PRIMARY KEY, filler TEXT); CREATE TABLE total (n INTEGER); INSERT INTO total VALUES (0)`)
	check(err)

	// Each transaction adds a row and raises the total, so a torn copy shows a difference.
	ctx, stop := context.WithCancel(t.Context())
	var writer sync.WaitGroup
	writes := 0
	started := make(chan struct{})
	writer.Go(func() {
		for ; ctx.Err() == nil; writes++ {
			tx, err := db.Write.Begin()
			if err == nil {
				_, err = tx.Exec("INSERT INTO pairs(filler) VALUES($1)", strings.Repeat("x", 2000))
			}
			if err == nil {
				_, err = tx.Exec("UPDATE total SET n=n+1")
			}
			if err == nil {
				err = tx.Commit()
			}
			if err != nil {
				t.Error(err)
				return
			}
			if writes == 20 {
				close(started)
			}
		}
	})
	<-started
	files := make([]string, 3)
	for i := range files {
		files[i] = filepath.Join(target, fmt.Sprintf("copy%d.db", i))
		if err := catalog.Backup(t.Context(), dir, files[i]); err != nil {
			t.Error(err)
		}
	}
	// The same copy through a pipe, as waystone backup - sends it.
	piped, err := os.OpenFile(filepath.Join(target, "piped.db"), os.O_CREATE|os.O_WRONLY, 0600)
	check(err)
	if size, err := catalog.WriteBackup(t.Context(), dir, piped); err != nil || size == 0 {
		t.Errorf("piped %d bytes: %v", size, err)
	}
	check(piped.Close())
	files = append(files, piped.Name())
	cancelled, cancel := context.WithCancel(t.Context())
	cancel()
	if catalog.Backup(cancelled, dir, filepath.Join(target, "cancelled.db")) == nil {
		t.Error("a cancelled backup reported success")
	}
	if _, err := catalog.WriteBackup(cancelled, dir, io.Discard); err == nil {
		t.Error("a cancelled piped backup reported success")
	}
	stop()
	writer.Wait()
	if t.Failed() {
		t.FailNow()
	}

	first, err := os.ReadFile(files[0])
	check(err)
	if err := catalog.Backup(t.Context(), dir, files[0]); err == nil || !strings.Contains(err.Error(), "already exists") {
		t.Fatalf("overwrote a file: %v", err)
	}
	if after, err := os.ReadFile(files[0]); err != nil || string(after) != string(first) {
		t.Fatal("a refused backup changed the existing file")
	}
	if catalog.Backup(t.Context(), t.TempDir(), filepath.Join(target, "missing.db")) == nil {
		t.Fatal("copied a database that does not exist")
	}
	if entries, err := os.ReadDir(target); err != nil || len(entries) != len(files) {
		t.Fatalf("failed backups left files behind: %v %v", entries, err)
	}

	for _, file := range files {
		if info, err := os.Stat(file); err != nil || (runtime.GOOS != "windows" && info.Mode().Perm() != 0600) {
			t.Fatalf("others can read the backup: %v %v", info, err)
		}
		restored := t.TempDir()
		check(os.Rename(file, filepath.Join(restored, "waystone.db")))
		db, _, copied := open(restored)
		var integrity string
		var rows, total int
		check(db.Read.QueryRow("SELECT (SELECT group_concat(integrity_check) FROM pragma_integrity_check),(SELECT count(*) FROM pairs),(SELECT n FROM total)").Scan(&integrity, &rows, &total))
		if integrity != "ok" || rows != total || rows < 20 || rows > writes {
			t.Fatalf("inconsistent copy: %s, %d rows, total %d of %d", integrity, rows, total, writes)
		}
		copied("POST", "/api/login", login, 204)
		var items []catalog.Shortcut
		check(json.Unmarshal([]byte(copied("GET", "/api/shortcuts", "", 200)), &items))
		if len(items) != 1 || !items[0].Favorite || items[0].Uses != 3 {
			t.Fatalf("lost a favorite or a count: %+v", items)
		}
		if to := copied("GET", "/s/go?q=photos", "", 302); !strings.HasSuffix(to, "https://photos.example.com/") {
			t.Fatalf("restored link opened %s", to)
		}
	}
}
