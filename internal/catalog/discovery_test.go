package catalog

import (
	"context"
	"database/sql"
	"encoding/json"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/testdb"
)

func TestDiscoveryDuringVisit(t *testing.T) {
	s := testStore(t, true)
	ctx, cancel := context.WithTimeout(t.Context(), 10*time.Second)
	defer cancel()
	items := []DiscoveredShortcut{{Key: "one", Shortcut: Shortcut{Keyword: "photos", Name: "Photos", URL: "https://photos.example.org"}}}
	_, err := s.SyncDiscovered(ctx, "docker", items)
	check(t, err)
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	check(t, err)
	defer tx.Rollback()
	_, err = tx.ExecContext(ctx, "UPDATE shortcuts SET uses=uses+1 WHERE source='docker'")
	check(t, err)
	items[0].Shortcut.URL += "/moved"
	done := make(chan error, 1)
	go func() {
		_, err := s.SyncDiscovered(ctx, "docker", items)
		done <- err
	}()
	waitForBlocked(t, ctx, tx)
	check(t, tx.Commit())
	check(t, <-done)
	got, err := s.ShortcutsPage(ctx, guest, "docker", MaxPageSize, 0)
	check(t, err)
	if len(got) != 1 || got[0].URL != items[0].Shortcut.URL || got[0].Uses != 1 {
		t.Fatal(got)
	}
}

func TestDiscovery(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exerciseDiscovery(t, false) })
	t.Run("PostgreSQL", func(t *testing.T) { exerciseDiscovery(t, true) })
}

func exerciseDiscovery(t *testing.T, postgres bool) {
	s := testStore(t, postgres)
	ctx := t.Context()
	sync := func(source string, wantSkipped int, items ...DiscoveredShortcut) {
		t.Helper()
		got, err := s.SyncDiscovered(ctx, source, items)
		check(t, err)
		if got.Skipped != wantSkipped || len(got.Details) != wantSkipped {
			t.Fatalf("skipped %d, want %d", got.Skipped, wantSkipped)
		}
	}
	photos := DiscoveredShortcut{Key: "ingresses/media/immich", Shortcut: Shortcut{
		Keyword: "Photos", Name: "Immich", URL: "https://photos.example.com", Category: "Media",
	}}
	sync("kubernetes", 0, photos)
	one := func() Shortcut {
		t.Helper()
		items, err := s.ShortcutsPage(ctx, guest, "kubernetes", MaxPageSize, 0)
		check(t, err)
		if len(items) != 1 {
			t.Fatal(items)
		}
		return items[0]
	}
	first := one()
	data, err := json.Marshal(first)
	check(t, err)
	if first.Source != "kubernetes" || first.Provider != "go" || first.Personal || first.Keyword != "photos" ||
		first.Icon != nil || first.Stale || first.Aliases == nil || first.Tags == nil || strings.Contains(string(data), photos.Key) {
		t.Fatal(first)
	}
	// Homepage names, IDs and unknown values, ending with automatic matching.
	for _, test := range [][2]string{{"grafana.png", "grafana"}, {"sh-octelium.svg", "octelium"}, {"wikijs.svg", "wiki-js"}, {"generic-books", "generic-books"},
		{"flux-cd.png", "flux-cd"}, {"romm.svg", "romm"}, {"homelable.svg", "homelable"}, {"cilium.png", "cilium"}, {"meshcentral.png", "meshcentral"}, {"sh-excalidash.svg", "excalidash"}, {"infisical.svg", "infisical"}, {"sh-backblaze.svg", "backblaze"}, {"ludus.svg", "ludus"}, {"talos.svg", "talos"}, {"sh-technitium.svg", "technitium"}, {"agentgateway.svg", "agentgateway"}, {"coder.svg", "coder"}, {"claude-code.svg", "claude-code"}, {"anthropic.svg", "claude"}, {"codex.svg", "codex"}, {"openai.svg", "openai"}, {"opencode.svg", "opencode"},
		{"kasm-workspaces.svg", "kasm-workspaces"}, {"rustfs.svg", "rustfs"}, {"mdi-book", ""}, {"Pi_Hole", "pi-hole"}, {"https://example.com/immich.png", ""}, {"immich", "immich"}, {"", ""}} {
		photos.Shortcut.Icon = &test[0]
		sync("kubernetes", 0, photos)
		if got := one(); got.ID != first.ID || (got.Icon == nil) != (test[1] == "") || (got.Icon != nil && *got.Icon != test[1]) {
			t.Fatal("icon", test[0], got.Icon)
		}
	}
	check(t, s.Favorite(ctx, guest, first.ID, true))
	res, err := s.Resolve(ctx, guest, "go", "photos", true)
	check(t, err)
	if res.URL != photos.Shortcut.URL {
		t.Fatal(res)
	}
	private := Shortcut{Provider: "go", Keyword: "photos", Name: "My photos", URL: "https://private.example.com", Personal: true}
	_, err = s.SaveShortcut(ctx, guest, "", private)
	check(t, err)
	photos.Shortcut.URL = "https://moved.example.com"
	sync("kubernetes", 0, photos)
	res, err = s.Resolve(ctx, guest, "go", "photos", false)
	check(t, err)
	if res.URL != private.URL || res.Match == nil || !res.Match.Personal || res.Match.Source != "" {
		t.Fatal("personal override was lost", res)
	}
	res, err = s.Resolve(ctx, admin, "go", "photos", false)
	check(t, err)
	if res.URL != photos.Shortcut.URL || res.Match == nil || res.Match.Personal || res.Match.Source != "kubernetes" {
		t.Fatal("URL change was not applied", res)
	}
	backup, err := s.Export(ctx, admin)
	check(t, err)
	if len(backup.Shortcuts) != 0 {
		t.Fatal(backup)
	}

	manual := Shortcut{Icon: new("proxmox"), Provider: "go", Name: "Manual", Keyword: "nas", URL: "https://nas.example.com", Aliases: []string{"files"}}
	_, err = s.SaveShortcut(ctx, admin, first.ID, manual)
	status(t, err, 404)
	status(t, s.DeleteShortcut(ctx, admin, first.ID), 404)
	_, err = s.SaveShortcut(ctx, admin, "", first)
	status(t, err, 400)
	_, err = s.Import(ctx, admin, `{"version":1,"shortcuts":[{"source":"docker","name":"Test","keyword":"test","provider":"go","url":"https://test.example.com"}]}`)
	status(t, err, 400)
	_, err = s.SaveShortcut(ctx, admin, "", manual)
	check(t, err)
	sync("docker", 1, photos)
	photos.Shortcut.Keyword = "files"
	photos.Identifier = "ingresses/media/immich"
	report, err := s.SyncDiscovered(ctx, "kubernetes", []DiscoveredShortcut{photos})
	check(t, err)
	if report.Skipped != 1 || len(report.Details) != 1 || report.Details[0] != (SkippedEntry{photos.Identifier, "Conflicts with a shared alias"}) {
		t.Fatal(report)
	}
	if !one().Stale {
		t.Fatal("alias conflict left a route active")
	}
	res, err = s.Resolve(ctx, admin, "go", "files", false)
	check(t, err)
	if res.URL != manual.URL {
		t.Fatal(res)
	}
	res, err = s.Resolve(ctx, admin, "go", "photos", false)
	check(t, err)
	if res.URL != "" || len(res.Suggestions) != 0 {
		t.Fatal("stale link resolved or suggested", res)
	}
	for _, fallback := range []string{"", "https://search.example.org/?q={q}"} {
		_, err = s.SaveProvider(ctx, admin, "go", Provider{Key: "go", Name: "Waystone", Enabled: true, Template: fallback})
		check(t, err)
		for _, u := range []auth.User{guest, admin, {}} {
			res, err = s.Resolve(ctx, u, "go", "photos", true)
			check(t, err)
			want := strings.ReplaceAll(fallback, "{q}", "photos")
			if u == guest {
				want = private.URL
			}
			if res.URL != want {
				t.Fatalf("retired keyword resolved to %q, expected %q", res.URL, want)
			}
		}
	}
	_, err = s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: "photos", Name: "Reclaimed", URL: manual.URL})
	check(t, err)
	photos.Shortcut.Keyword, photos.Shortcut.URL = "pictures", "https://new.example.com"
	sync("kubernetes", 0, photos)
	s.WaitForVisits()
	if v := one(); v.ID != first.ID || v.URL != photos.Shortcut.URL || v.Stale || !v.Favorite || v.Uses != 1 {
		t.Fatal(v)
	}
	sync("kubernetes", 0)
	status(t, s.DeleteShortcut(ctx, guest, first.ID), 404)
	check(t, s.DeleteShortcut(ctx, admin, first.ID))
}

func TestDiscoveryRejectsAmbiguity(t *testing.T) {
	s, ctx := testStore(t, false), t.Context()
	item := func(id, keyword, url string) DiscoveredShortcut {
		return DiscoveredShortcut{Key: id, Shortcut: Shortcut{Keyword: keyword, Name: id, URL: url}}
	}
	const url = "https://example.com"
	items := []DiscoveredShortcut{
		item("a", "photos", url), item("b", "PHOTOS", url),
		item("c", "files", url), item("c", "nas", url),
		item("d", "template", url+"/{q}"), item("e", "bad", "file:///tmp"),
		item("f", "one", url+"/one"), item("g", "two", url+"/two"),
	}
	_, err := s.SyncDiscovered(ctx, "unknown", items)
	status(t, err, 400)
	sync := func() {
		t.Helper()
		skipped, err := s.SyncDiscovered(ctx, "docker", items)
		check(t, err)
		if skipped.Skipped != 6 {
			t.Fatalf("skipped %d", skipped.Skipped)
		}
	}
	sync()
	var before, after int
	check(t, s.DB.Write.QueryRow("SELECT total_changes()").Scan(&before))
	sync()
	check(t, s.DB.Write.QueryRow("SELECT total_changes()").Scan(&after))
	if before != after {
		t.Fatal("identical snapshot caused database writes")
	}
	items[6].Shortcut.Keyword, items[7].Shortcut.Keyword = "two", "one"
	sync()
	// A failed write after retiring a mapping must leave the old snapshot intact.
	_, err = s.DB.Write.Exec(`CREATE TRIGGER fail_insert BEFORE INSERT ON keywords BEGIN SELECT RAISE(ABORT, 'test'); END`)
	check(t, err)
	if _, err = s.SyncDiscovered(ctx, "docker", []DiscoveredShortcut{item("g", "three", url)}); err == nil {
		t.Fatal("expected insert failure")
	}
	res, err := s.Resolve(ctx, guest, "go", "one", false)
	check(t, err)
	if res.URL != url+"/two" {
		t.Fatal(res)
	}
}

func TestSkippedReport(t *testing.T) {
	items := make([]DiscoveredShortcut, 25)
	for i := range items {
		items[i] = DiscoveredShortcut{Key: "label-" + strconv.Itoa(i), Identifier: "container-" + strconv.Itoa(i),
			Shortcut: Shortcut{Name: "private name", Keyword: "bad keyword", URL: "https://hidden.example.org"}}
	}
	items[0].Identifier = "https://hidden.example.org"
	items[2].Identifier = "ingresses/" + strings.Repeat("a", 63) + "/" + strings.Repeat("b", 253)
	items[3].Identifier = strings.Repeat("x", 513)
	_, report := discoverySnapshot(items)
	data, err := json.Marshal(report)
	check(t, err)
	if report.Skipped != 25 || len(report.Details) != 20 || report.Details[1] != (SkippedEntry{"container-1", "Invalid keyword"}) {
		t.Fatal(report)
	}
	if report.Details[2].Identifier != items[2].Identifier || report.Details[3].Identifier != "Unknown resource" {
		t.Fatal("incorrect resource name bounds", report)
	}
	for _, raw := range []string{"hidden", "private", "label-", "bad keyword"} {
		if strings.Contains(string(data), raw) {
			t.Fatal("unsafe skip report", string(data))
		}
	}
}

func TestCatalogMigration(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exerciseMigration(t, false) })
	t.Run("PostgreSQL", func(t *testing.T) { exerciseMigration(t, true) })
}

func exerciseMigration(t *testing.T, postgres bool) {
	ctx := t.Context()
	dir := t.TempDir()
	driver, dsn := "sqlite", filepath.Join(dir, "waystone.db")
	var pgURL string
	index := `SELECT EXISTS (SELECT 1 FROM pragma_index_info('shortcuts_owner') WHERE name='owner')`
	if postgres {
		driver, dsn = "pgx", testdb.Postgres(t)
		pgURL = dsn
		index = `SELECT EXISTS (SELECT 1 FROM pg_indexes WHERE schemaname=current_schema()
 AND tablename='shortcuts' AND indexname='shortcuts_owner' AND indexdef LIKE '%(owner)')`
	}
	if existing, err := OpenExisting(ctx, dir, pgURL); err == nil {
		existing.Close()
		t.Fatal("recovery initialized a database")
	}
	if !postgres {
		if _, err := os.Stat(dsn); !os.IsNotExist(err) {
			t.Fatal("recovery created a SQLite file")
		}
	}
	db, err := sql.Open(driver, dsn)
	check(t, err)
	defer db.Close()
	_, err = db.Exec("CREATE TABLE schema_versions (version INTEGER PRIMARY KEY); INSERT INTO schema_versions VALUES (1)")
	check(t, err)
	for _, stmt := range migrations[0] {
		_, err = db.Exec(stmt)
		check(t, err)
	}
	_, err = db.Exec("UPDATE providers SET uses=7 WHERE id='go'")
	check(t, err)
	_, err = db.Exec(`INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags,uses)
 VALUES('old','go','nas','Storage','https://nas.example.com','[]','','[]',7)`)
	check(t, err)
	_, err = db.Exec("INSERT INTO users(id,username,admin) VALUES('eve','eve',FALSE)")
	check(t, err)
	_, err = db.Exec("INSERT INTO favorites(user_id,shortcut) VALUES('eve','old')")
	check(t, err)
	_, err = db.Exec("INSERT INTO sessions(digest,user_id,expires) VALUES('kept','eve',1000000)")
	check(t, err)
	_, err = db.Exec(`INSERT INTO users(id,username,admin,issuer,subject) VALUES
		('sso','sso',TRUE,'https://id.example.org','one'),('away','away',TRUE,'https://id.example.org','two')`)
	check(t, err)
	_, err = db.Exec("INSERT INTO sessions(digest,user_id,expires) VALUES('first','sso',100),('last','sso',1000000)")
	check(t, err)
	if existing, err := OpenExisting(ctx, dir, pgURL); err == nil {
		existing.Close()
		t.Fatal("recovery opened an incompatible schema")
	}
	upgraded, err := Open(ctx, dir, pgURL)
	check(t, err)
	check(t, upgraded.Close())
	existing, err := OpenExisting(ctx, dir, pgURL)
	check(t, err)
	defer existing.Close()
	items, err := NewStore(existing).ShortcutsPage(ctx, guest, "", MaxPageSize, 0)
	check(t, err)
	if len(items) != 1 || items[0].Source != "" || items[0].Stale || items[0].Icon != nil || !items[0].Favorite || items[0].Uses != 7 {
		t.Fatal(items)
	}
	ps, err := NewStore(existing).Providers(ctx)
	check(t, err)
	if len(ps) != 1 || ps[0].Uses != 7 || ps[0].Icon != nil {
		t.Fatal(ps)
	}
	var locked bool
	check(t, db.QueryRowContext(ctx, "SELECT import_locked FROM providers WHERE id='go'").Scan(&locked))
	if !locked {
		t.Fatal("upgrade lost default provider use")
	}
	// A session from before the upgrade keeps its end and can be renewed until day 30.
	var expires, ends int64
	check(t, db.QueryRowContext(ctx, "SELECT expires,ends FROM sessions WHERE digest='kept'").Scan(&expires, &ends))
	if expires != 1000000 || ends != 1000000+23*24*60*60 {
		t.Fatal("upgrade changed an existing session", expires, ends)
	}
	for id, want := range map[string]int64{"sso": ends, "away": 0} {
		var until int64
		check(t, db.QueryRowContext(ctx, "SELECT oidc_admin_until FROM users WHERE id=$1", id).Scan(&until))
		if until != want {
			t.Fatalf("administrator deadline for %s = %d, want %d", id, until, want)
		}
	}
	var indexed bool
	check(t, db.QueryRowContext(ctx, index).Scan(&indexed))
	if !indexed {
		t.Fatal("missing index on shortcuts.owner after upgrade")
	}
}
