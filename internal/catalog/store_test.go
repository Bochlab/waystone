package catalog

import (
	"context"
	"encoding/json"
	"errors"
	"strconv"
	"testing"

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

func testStore(t testing.TB, dsn string) Store {
	t.Helper()
	db, err := Open(t.Context(), t.TempDir(), dsn)
	check(t, err)
	t.Cleanup(func() { db.Close() })
	check(t, migrate(t.Context(), db))
	_, err = db.Exec("INSERT INTO users(id,username,admin) VALUES('adam','adam',TRUE),('eve','eve',FALSE)")
	check(t, err)
	return Store{DB: db}
}

func TestCatalog(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exercise(t, testStore(t, "")) })
	t.Run("PostgreSQL", func(t *testing.T) { exercise(t, testStore(t, testdb.Postgres(t))) })
}

func exercise(t *testing.T, s Store) {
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
	items, err := s.Shortcuts(ctx, guest, "apps PIC meDia")
	check(t, err)
	if len(items) != 1 || !items[0].Favorite || items[0].Uses != 3 {
		t.Fatal(items)
	}
	_, err = s.Shortcuts(ctx, guest, "invalid\x00")
	status(t, err, 400)
	res, err := s.Resolve(ctx, admin, "go", "phtos", false)
	check(t, err)
	if len(res.Suggestions) != 1 || res.Suggestions[0].Favorite {
		t.Fatal(res)
	}
	res, err = s.Resolve(ctx, auth.User{}, "go", "phtos", false)
	check(t, err)
	if len(res.Suggestions) != 0 {
		t.Fatal("anonymous enumeration")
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
	p := Provider{Name: "GitHub", Key: "git", Template: "https://github.com/search?q={q}", Enabled: true}
	_, err = s.SaveProvider(ctx, guest, "", p)
	status(t, err, 403)
	p, err = s.SaveProvider(ctx, admin, "", p)
	check(t, err)
	res, err = s.Resolve(ctx, guest, "git", "two words", false)
	check(t, err)
	if res.URL != "https://github.com/search?q=two%20words" {
		t.Fatal(res)
	}
	res, err = s.Resolve(ctx, guest, "git", "a/b & c", true)
	check(t, err)
	if res.URL != "https://github.com/search?q=a%2Fb%20%26%20c" {
		t.Fatal(res)
	}
	other.Provider = "git"
	other.Aliases = nil
	_, err = s.SaveShortcut(ctx, admin, other.ID, other)
	check(t, err)
	status(t, s.DeleteProvider(ctx, admin, p.ID), 409)
	p.Key = "gh"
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
		fresh := testStore(t, "")
		counts, err := fresh.Import(ctx, admin, string(data))
		check(t, err)
		if counts.Shortcuts != 2 {
			t.Fatal(counts)
		}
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
	_, err = s.DB.Exec("DELETE FROM users WHERE id='eve'")
	check(t, err)
	var n int
	check(t, s.DB.QueryRow("SELECT count(*) FROM keywords WHERE scope='eve'").Scan(&n))
	if n != 0 {
		t.Fatal("personal aliases survived deletion")
	}
}

func BenchmarkResolve(b *testing.B) {
	s := testStore(b, "")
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
