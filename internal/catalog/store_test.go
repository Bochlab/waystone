package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"errors"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/testdb"
	"go.yaml.in/yaml/v3"
)

func check(t testing.TB, err error) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
}

func status(t *testing.T, err error, want int) {
	t.Helper()
	var p *Problem
	if !errors.As(err, &p) || p.Status != want {
		t.Fatalf("wanted %d, got %v", want, err)
	}
}

var admin = auth.User{ID: "adam", Admin: true}
var guest = auth.User{ID: "eve"}

func testStore(t testing.TB, postgres bool) Store {
	t.Helper()
	var dsn string
	if postgres {
		dsn = testdb.Postgres(t)
	}
	db, err := Open(t.Context(), t.TempDir(), dsn)
	check(t, err)
	t.Cleanup(func() { db.Close() })
	check(t, migrate(t.Context(), db.Write))
	_, err = db.Write.Exec("INSERT INTO users(id,username,admin) VALUES('adam','adam',TRUE),('eve','eve',FALSE)")
	check(t, err)
	store := NewStore(db)
	t.Cleanup(store.WaitForVisits)
	return store
}

func TestCatalog(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exercise(t, false) })
	t.Run("PostgreSQL", func(t *testing.T) { exercise(t, true) })
}

func exercise(t *testing.T, postgres bool) {
	s := testStore(t, postgres)
	ctx := t.Context()
	resolve := func(user auth.User, q, want string) {
		t.Helper()
		result, err := s.Resolve(ctx, user, "go", q, true)
		check(t, err)
		if result.URL != want {
			t.Fatalf("%q => %q (%s), want %q", q, result.URL, result.Message, want)
		}
	}
	shared := Shortcut{Name: "Photo library", Provider: "go", Keyword: "Photos", URL: "https://photos.local", Aliases: []string{"pic"}, Category: "Apps", Tags: []string{"media"}}
	_, err := s.SaveShortcut(ctx, guest, "", shared)
	status(t, err, 403)
	shared, err = s.SaveShortcut(ctx, admin, "", shared)
	check(t, err)
	personal := Shortcut{Name: "Personal", Provider: "go", Keyword: "pic", URL: "https://my.host/{1}/{2}", Personal: true}
	private, err := s.SaveShortcut(ctx, guest, "", personal)
	check(t, err)
	resolve(guest, "PIC hello g/o", "https://my.host/hello/g%2Fo")
	resolve(guest, "pic hello", "")
	resolve(guest, "pic album ..", "")
	resolve(admin, "pic", "https://photos.local")
	resolve(auth.User{}, "pic", "https://photos.local")
	resolve(guest, "photos", "https://photos.local")
	status(t, s.DeleteShortcut(ctx, admin, private.ID), 404)
	status(t, s.Favorite(ctx, admin, private.ID, true), 404)
	_, err = s.SaveShortcut(ctx, admin, private.ID, shared)
	status(t, err, 404)
	_, err = s.SaveShortcut(ctx, guest, shared.ID, personal)
	status(t, err, 404)
	check(t, s.Favorite(ctx, guest, shared.ID, true))
	s.WaitForVisits()
	counts, err := s.Usage(ctx, guest)
	check(t, err)
	if counts.Providers["go"] != 3 || counts.Shortcuts[private.ID] != 1 || counts.Shortcuts[shared.ID] != 3 {
		t.Fatal(counts)
	}
	counts, err = s.Usage(ctx, admin)
	check(t, err)
	// The provider count must not reveal the member's visit to a personal link either.
	if len(counts.Shortcuts) != 1 || counts.Shortcuts[shared.ID] != 3 || counts.Providers["go"] != 3 {
		t.Fatal("private usage leaked", counts)
	}
	items, err := s.ShortcutsPage(ctx, guest, "apps PIC meDia", MaxPageSize, 0)
	check(t, err)
	if len(items) != 1 || !items[0].Favorite || items[0].Uses != 3 {
		t.Fatal(items)
	}
	_, err = s.ShortcutsPage(ctx, guest, "invalid\x00", MaxPageSize, 0)
	status(t, err, 400)
	res, err := s.Resolve(ctx, admin, "go", "  Potos  holiday album", false)
	check(t, err)
	if res.MissingKeyword != "potos" || len(res.Suggestions) != 1 || res.Suggestions[0].ID != shared.ID || res.Suggestions[0].Favorite {
		t.Fatal(res)
	}
	res, err = s.Resolve(ctx, auth.User{}, "go", "potos", false)
	check(t, err)
	if res.MissingKeyword != "" || len(res.Suggestions) != 0 {
		t.Fatal("anonymous enumeration")
	}
	for _, q := range []string{"", "pic", "pic one", "pic album ..", "not/valid", strings.Repeat("a", 65)} {
		res, err := s.Resolve(ctx, guest, "go", q, false)
		check(t, err)
		if res.MissingKeyword != "" {
			t.Fatalf("unexpected new keyword for %q: %+v", q, res)
		}
	}
	res, err = s.Preview(ctx, admin, "go", "PIC", nil)
	check(t, err)
	if res.Match == nil || res.Match.Alias != "pic" || res.Match.Keyword != "photos" || res.Match.Personal || res.Fallback {
		t.Fatal(res)
	}
	res, err = s.Preview(ctx, auth.User{}, "go", "pic", nil)
	check(t, err)
	if res.Match != nil {
		t.Fatal("anonymous match detail")
	}
	private.Aliases = []string{"photos"}
	_, err = s.SaveShortcut(ctx, guest, private.ID, private)
	check(t, err)
	res, err = s.Resolve(ctx, guest, "go", "phtos", false)
	check(t, err)
	if len(res.Suggestions) != 1 || res.Suggestions[0].ID != private.ID {
		t.Fatalf("suggested a keyword that opens a different shortcut: %+v", res)
	}
	other := Shortcut{Provider: "go", Keyword: "lab", Name: "Lab", URL: "http://lab"}
	other, err = s.SaveShortcut(ctx, admin, "", other)
	check(t, err)
	other.Aliases = []string{"PIC"}
	_, err = s.SaveShortcut(ctx, admin, other.ID, other)
	status(t, err, 409)
	resolve(admin, "lab", "http://lab")
	p := Provider{Name: "GitHub", Key: "git", Template: "https://git.example/search?q={q}", Enabled: true}
	_, err = s.SaveProvider(ctx, guest, "", p)
	status(t, err, 403)
	p, err = s.SaveProvider(ctx, admin, "", p)
	check(t, err)
	_, err = s.SaveProvider(ctx, admin, "", p)
	status(t, err, 409)
	duplicate := p
	duplicate.Key = "go"
	_, err = s.SaveProvider(ctx, admin, p.ID, duplicate)
	status(t, err, 409)
	res, err = s.Resolve(ctx, guest, "git", "two words", false)
	check(t, err)
	if !res.Fallback || res.Match != nil || res.MissingKeyword != "" || res.URL != "https://git.example/search?q=two%20words" {
		t.Fatal(res)
	}
	res, err = s.Resolve(ctx, guest, "git", "a/b & c", true)
	check(t, err)
	if res.URL != "https://git.example/search?q=a%2Fb%20%26%20c" {
		t.Fatal(res)
	}
	other.Provider = "git"
	other.Aliases = nil
	_, err = s.SaveShortcut(ctx, admin, other.ID, other)
	check(t, err)
	status(t, s.DeleteProvider(ctx, admin, p.ID), 409)
	s.WaitForVisits()
	p.Key = "gh"
	p.Template = "https://git.example/{q}"
	p, err = s.SaveProvider(ctx, admin, p.ID, p)
	check(t, err)
	if p.Uses != 1 {
		t.Fatal(p)
	}
	res, err = s.Resolve(ctx, guest, "gh", "lab", false)
	check(t, err)
	if res.URL != "http://lab" {
		t.Fatal("rename lost mapping", res)
	}
	res, err = s.Preview(ctx, guest, "gh", "..", nil)
	check(t, err)
	if res.Fallback || res.URL != "" || res.Message == "" {
		t.Fatal("failed template expansion should stay local", res)
	}
	p.Enabled = false
	_, err = s.SaveProvider(ctx, admin, p.ID, p)
	check(t, err)
	res, err = s.Resolve(ctx, guest, "gh", "lab", false)
	check(t, err)
	if res.URL != "" {
		t.Fatal("disabled provider resolved")
	}
	backup, err := s.Export(ctx, admin)
	check(t, err)
	if len(backup.Shortcuts) != 2 || len(backup.Providers) != 2 {
		t.Fatal(backup)
	}
	userBackup, err := s.Export(ctx, guest)
	check(t, err)
	if len(userBackup.Shortcuts) != 1 || len(userBackup.Providers) != 0 {
		t.Fatal(userBackup)
	}
	for _, marshal := range []func(any) ([]byte, error){json.Marshal, yaml.Marshal} {
		data, err := marshal(backup)
		check(t, err)
		fresh := testStore(t, postgres)
		preview, err := fresh.PreviewImport(ctx, admin, string(data))
		check(t, err)
		_, err = fresh.PreviewImport(ctx, guest, string(data))
		status(t, err, 403)
		counts, err := fresh.Import(ctx, admin, string(data))
		check(t, err)
		if counts != preview || counts.Shortcuts != 2 {
			t.Fatal(counts)
		}
		_, err = fresh.PreviewImport(ctx, admin, string(data))
		status(t, err, 409)
		_, err = fresh.Import(ctx, admin, string(data))
		status(t, err, 409)
		_, err = fresh.Import(ctx, guest, string(data))
		status(t, err, 403)
	}
	_, err = s.Import(ctx, admin, `{"version":1,"providers":[{"key":"new","name":"New"}],"shortcuts":[{"url":"file:///a"}]}`)
	status(t, err, 400)
	ps, err := s.Providers(ctx)
	check(t, err)
	if len(ps) != 2 {
		t.Fatal("partial import", ps)
	}
	check(t, s.DeleteShortcut(ctx, admin, other.ID))
	check(t, s.DeleteProvider(ctx, admin, p.ID))
	_, err = s.DB.Write.Exec("DELETE FROM users WHERE id='eve'")
	check(t, err)
	var n int
	check(t, s.DB.Read.QueryRow("SELECT count(*) FROM keywords WHERE scope='eve'").Scan(&n))
	if n != 0 {
		t.Fatal("personal aliases survived deletion")
	}
}

// Hold a lock until a catalog operation is waiting for it, then commit a rename.
func renameDuring(t *testing.T, lock string, operation func(context.Context, Store) error) (Store, error) {
	t.Helper()
	s := testStore(t, true)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	p, err := s.SaveProvider(ctx, admin, "", Provider{Key: "before", Name: "Before", Template: "https://search.example.org/?q={q}", Enabled: true})
	check(t, err)
	_, err = s.SaveShortcut(ctx, admin, "", Shortcut{Provider: p.Key, Keyword: "test", Name: "Test", URL: "https://app.example.com/"})
	check(t, err)
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	check(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, lock)
	check(t, err)
	done := make(chan error, 1)
	go func() { done <- operation(ctx, s) }()
	waitForBlocked(t, ctx, tx)
	_, err = tx.ExecContext(ctx, "UPDATE providers SET key='after' WHERE id=$1", p.ID)
	check(t, err)
	check(t, tx.Commit())
	return s, <-done
}

func waitForBlocked(t *testing.T, ctx context.Context, tx *sql.Tx) {
	t.Helper()
	for {
		var waiting bool
		check(t, tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM pg_locks WHERE NOT granted AND pg_backend_pid() = ANY(pg_blocking_pids(pid)))").Scan(&waiting))
		if waiting {
			break
		}
		time.Sleep(time.Millisecond)
	}
}

func TestExportSnapshot(t *testing.T) {
	var data Export
	_, err := renameDuring(t, "LOCK TABLE shortcuts IN ACCESS EXCLUSIVE MODE", func(ctx context.Context, s Store) error {
		var err error
		data, err = s.Export(ctx, admin)
		return err
	})
	check(t, err)
	if len(data.Shortcuts) != 1 || data.Shortcuts[0].Provider != "before" {
		t.Fatalf("inconsistent snapshot: %+v", data)
	}
}

const lockProvider = "SELECT id FROM providers WHERE key='before' FOR UPDATE"

func TestResolveDuringRename(t *testing.T) {
	for name, lock := range map[string]string{"Lookup": "LOCK TABLE keywords IN ACCESS EXCLUSIVE MODE", "Count": lockProvider} {
		t.Run(name, func(t *testing.T) {
			var hit Resolution
			s, err := renameDuring(t, lock, func(ctx context.Context, s Store) error {
				var err error
				hit, err = s.Resolve(ctx, guest, "before", "test", true)
				return err
			})
			check(t, err)
			// If the lookup starts after the rename, the old provider is unavailable.
			if name == "Lookup" && hit.Message == "This provider is unavailable." && hit.URL == "" {
				return
			}
			if hit.URL != "https://app.example.com/" {
				t.Fatalf("saved shortcut resolved to %q", hit.URL)
			}
			s.WaitForVisits()
			ps, err := s.Providers(t.Context())
			check(t, err)
			if len(ps) != 2 || ps[0].Key != "after" || ps[0].Uses != 1 {
				t.Fatalf("lost provider count after rename: %+v", ps)
			}
		})
	}
}

func TestSaveDuringRename(t *testing.T) {
	s, err := renameDuring(t, lockProvider, func(ctx context.Context, s Store) error {
		_, err := s.SaveShortcut(ctx, guest, "", Shortcut{Provider: "before", Keyword: "new", Name: "New", URL: "https://new.example.org/", Personal: true})
		return err
	})
	status(t, err, 409)
	data, err := s.Export(t.Context(), guest)
	check(t, err)
	if len(data.Shortcuts) != 0 {
		t.Fatal("partial save during rename")
	}
}

func TestProviderRenameBackInvalidatesIntermediateDraft(t *testing.T) {
	s := testStore(t, true)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	p, err := s.SaveProvider(ctx, admin, "", Provider{Key: "lab", Name: "Lab", Enabled: true})
	check(t, err)
	_, err = s.SaveShortcut(ctx, guest, "", Shortcut{Provider: p.Key, Keyword: "docs", Name: "Docs", URL: "https://docs.example.org/", Personal: true})
	check(t, err)

	// Hold the first rename open while a legacy client saves the original key.
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	check(t, err)
	defer tx.Rollback()
	renamed := p
	renamed.Key = "work"
	check(t, s.saveProvider(ctx, tx, p.ID, &renamed))
	draft, err := scanShortcut(tx.QueryRowContext(ctx, "SELECT "+shortcutColumns+" FROM shortcuts s", guest.ID))
	check(t, err)
	done := make(chan error, 1)
	p.EditVersion = nil
	go func() {
		_, err := s.SaveProvider(ctx, admin, p.ID, p)
		done <- err
	}()
	waitForBlocked(t, ctx, tx)
	check(t, tx.Commit())
	check(t, <-done)

	// Reusing the intermediate key must not let the draft move to a different provider.
	_, err = s.SaveProvider(ctx, admin, "", Provider{Key: "work", Name: "Replacement", Enabled: true})
	check(t, err)
	_, err = s.SaveShortcut(ctx, guest, draft.ID, draft)
	status(t, err, 409)
	hit, err := s.Resolve(ctx, guest, "lab", "docs", false)
	check(t, err)
	if hit.URL != draft.URL {
		t.Fatalf("lost original shortcut after rename: %+v", hit)
	}
}

func BenchmarkResolve(b *testing.B) {
	s := testStore(b, false)
	ctx := context.Background()
	for i := 0; i < 1000; i++ {
		_, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: "a" + strconv.Itoa(i), Name: "Test", URL: "https://example.org"})
		check(b, err)
	}
	for b.Loop() {
		result, err := s.Resolve(ctx, admin, "go", "a530", true)
		if err != nil || result.URL == "" {
			b.Fatal(result, err)
		}
	}
}

func TestDeleteDuringVisit(t *testing.T) {
	s := testStore(t, true)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	item, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: "temp", Name: "Temporary", URL: "https://example.org/"})
	check(t, err)
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	check(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "DELETE FROM shortcuts WHERE id=$1", item.ID)
	check(t, err)
	_, err = s.Resolve(ctx, guest, "go", "temp", true)
	check(t, err)
	waitForBlocked(t, ctx, tx)
	check(t, tx.Commit())
	s.WaitForVisits()
	ps, err := s.Providers(ctx)
	check(t, err)
	if s.VisitFailures() != 0 || ps[0].Uses != 0 {
		t.Fatalf("deletion caused %d failures, provider uses %d", s.VisitFailures(), ps[0].Uses)
	}
}

func TestVisitCapacity(t *testing.T) {
	s := NewStore(nil)
	s.visits.running = true // Hold the batch without starting a database worker.
	for i := range 1025 {
		s.count(visit{"go", strconv.Itoa(i), false})
	}
	s.count(visit{"go", "0", false})
	if len(s.visits.pending) != 1024 || s.visits.dropped != 1 || s.visits.pending[visit{"go", "0", false}] != 2 {
		t.Fatal("full batches should coalesce existing pairs and drop only new ones")
	}
}

func TestDirectoryRevision(t *testing.T) {
	s := testStore(t, false)
	ctx := t.Context()
	a, b := s.Revision(admin.ID), s.Revision(guest.ID)
	if a.Directory == b.Directory || a.Directory == "" || b.Directory == "" || a.Usage == "" {
		t.Fatal("revisions must be account-specific")
	}
	item := Shortcut{Provider: "go", Keyword: "docs", Name: "Docs", URL: "https://docs.example.org", Personal: true}
	private, err := s.SaveShortcut(ctx, guest, "", item)
	check(t, err)
	if s.Revision(admin.ID) != a || s.Revision(guest.ID) == b {
		t.Fatal("private change invalidated the wrong directory")
	}
	b = s.Revision(guest.ID)
	_, err = s.SaveShortcut(ctx, guest, "", item)
	status(t, err, 409)
	_, err = s.Resolve(ctx, guest, "go", item.Keyword, false)
	check(t, err)
	if s.Revision(guest.ID) != b {
		t.Fatal("preview or failed write invalidated the directory")
	}
	check(t, s.DeleteShortcut(ctx, guest, private.ID))
	if s.Revision(guest.ID) == b || s.Revision(admin.ID) != a {
		t.Fatal("private deletion invalidated the wrong directory")
	}
	item.Personal = false
	items := []DiscoveredShortcut{{Key: "one", Shortcut: item}}
	_, err = s.SyncDiscovered(ctx, "docker", items)
	check(t, err)
	if s.Revision(admin.ID) == a {
		t.Fatal("discovery missed")
	}
	a = s.Revision(admin.ID)
	_, err = s.SyncDiscovered(ctx, "docker", items)
	check(t, err)
	if s.Revision(admin.ID) != a {
		t.Fatal("unchanged sync invalidated the directory")
	}
	_, err = s.Resolve(ctx, guest, "go", item.Keyword, true)
	check(t, err)
	s.WaitForVisits()
	if after := s.Revision(admin.ID); after.Usage == a.Usage || after.Directory != a.Directory {
		t.Fatal("visit should refresh counts without invalidating the page order")
	}
	for i := range 1100 {
		s.Revision(strconv.Itoa(i))
	}
	if len(s.revisions.tokens) > 1024 {
		t.Fatal("unbounded directory revisions")
	}
}

func TestCompetingSaves(t *testing.T) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t, postgres)
			ctx := t.Context()
			p, err := s.SaveProvider(ctx, admin, "", Provider{Key: "lab", Name: "Lab", Enabled: true})
			check(t, err)
			link, err := s.SaveShortcut(ctx, guest, "", Shortcut{Provider: p.Key, Name: "Photos", Keyword: "photos", URL: "https://old.example.org", Personal: true})
			check(t, err)
			_, err = s.Resolve(ctx, guest, p.Key, link.Keyword, true)
			check(t, err)
			s.WaitForVisits()
			if link.EditVersion == nil || p.EditVersion == nil {
				t.Fatal("missing edit versions")
			}

			// Both drafts predate a visit. Exactly one writer can win each race.
			for _, provider := range []bool{false, true} {
				type result struct {
					url string
					err error
				}
				results := make(chan result, 2)
				for _, host := range []string{"https://one.example.org/", "https://two.example.org/"} {
					go func() {
						if provider {
							draft := p
							draft.Template = host + "{q}"
							_, err := s.SaveProvider(ctx, admin, p.ID, draft)
							results <- result{host + "missing", err}
						} else {
							draft := link
							draft.URL = host
							_, err := s.SaveShortcut(ctx, guest, link.ID, draft)
							results <- result{host, err}
						}
					}()
				}
				winner, loser := <-results, <-results
				if winner.err != nil {
					winner, loser = loser, winner
				}
				check(t, winner.err)
				status(t, loser.err, 409)
				q := link.Keyword
				if provider {
					q = "missing"
				}
				r, err := s.Resolve(ctx, guest, p.Key, q, false)
				check(t, err)
				if r.URL != winner.url {
					t.Fatalf("got %s, want %s", r.URL, winner.url)
				}
			}
		})
	}
}

func TestShortcutDraftChanges(t *testing.T) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t, postgres)
			ctx := t.Context()
			p, err := s.SaveProvider(ctx, admin, "", Provider{Key: "lab", Name: "Lab", Enabled: true})
			check(t, err)
			link, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: p.Key, Name: "Photos", Keyword: "photos", URL: "https://example.org"})
			check(t, err)
			// Another account's star cannot invalidate the administrator's draft.
			check(t, s.Favorite(ctx, guest, link.ID, true))
			link, err = s.SaveShortcut(ctx, admin, link.ID, link)
			check(t, err)
			// The same account stars the shortcut in another tab before a rename.
			check(t, s.Favorite(ctx, admin, link.ID, true))
			link.Keyword = "immich"
			_, err = s.SaveShortcut(ctx, admin, link.ID, link)
			status(t, err, 409)
			for _, user := range []auth.User{admin, guest} {
				items, err := s.ShortcutsPage(ctx, user, "", 1, 0)
				check(t, err)
				if len(items) != 1 || items[0].Keyword != "photos" || !items[0].Favorite {
					t.Fatalf("stale rename changed %s's shortcut: %+v", user.ID, items)
				}
				if user.Admin {
					link = items[0]
				}
			}
			link.Favorite = false
			link, err = s.SaveShortcut(ctx, admin, link.ID, link)
			check(t, err)
			p.Key = "work"
			_, err = s.SaveProvider(ctx, admin, p.ID, p)
			check(t, err)
			_, err = s.SaveShortcut(ctx, admin, link.ID, link)
			status(t, err, 409)
		})
	}
}
