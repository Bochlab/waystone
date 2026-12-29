package catalog

import (
	"bytes"
	"context"
	"encoding/json/v2"
	"io"
	"runtime"
	"strconv"
	"strings"
	"testing"

	"github.com/bochlab/waystone/internal/auth"
)

func TestDuplicateImportProviders(t *testing.T) {
	const original = `{"key":"go","name":"Waystone","enabled":true}`
	const custom = `{"key":" GO ","name":"Custom","enabled":true}`
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t, postgres)
			ctx := t.Context()
			for _, pair := range []string{original + "," + custom, custom + "," + original, original + "," + original} {
				_, err := s.Import(ctx, admin, `{"version":1,"providers":[{"key":"new","name":"New"},`+pair+`]}`)
				status(t, err, 409)
			}
			ps, err := s.Providers(ctx)
			check(t, err)
			if len(ps) != 1 || ps[0].Name != "Waystone" {
				t.Fatalf("partial import: %+v", ps)
			}
		})
	}
}

func TestImportAfterFirstNavigation(t *testing.T) {
	const external = `{"version":1,"providers":[{"key":"go","name":"Waystone","enabled":true,"template":"https://search.example.org/?q={q}"}]}`
	const same = `{"version":1,"providers":[{"key":"go","name":"Waystone","enabled":true}]}`
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			s := testStore(t, postgres)
			link, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: "photos", Name: "Photos", URL: "https://photos.example.org/"})
			check(t, err)
			_, err = s.Resolve(ctx, guest, "go", "photos", false)
			check(t, err)
			_, err = s.Resolve(ctx, guest, "go", "missing", true)
			check(t, err)
			_, err = s.PreviewImport(ctx, admin, external)
			check(t, err)
			block := `CREATE TRIGGER block_count BEFORE UPDATE OF uses ON shortcuts BEGIN SELECT RAISE(ABORT,'blocked'); END`
			if postgres {
				block = `ALTER TABLE shortcuts ADD CONSTRAINT block_count CHECK (uses=0)`
			}
			_, err = s.DB.Write.Exec(block)
			check(t, err)
			s.visits.running = true // Hold the first batch until after the import attempts.
			r, err := s.Resolve(ctx, guest, "go", "photos", true)
			check(t, err)
			if r.URL != link.URL {
				t.Fatal("missing hit")
			}
			protected := func(store Store) {
				t.Helper()
				_, err := store.PreviewImport(ctx, admin, external)
				status(t, err, 409)
				_, err = store.Import(ctx, admin, external)
				status(t, err, 409)
				got, err := store.Import(ctx, admin, same)
				check(t, err)
				if got.Providers != 0 {
					t.Fatal("matching default was replaced")
				}
			}
			protected(s)
			s.writeVisits()
			if s.VisitFailures() != 1 {
				t.Fatal("expected a failed counter transaction")
			}
			protected(NewStore(s.DB))
		})
	}
}

func TestImportFormats(t *testing.T) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t, postgres)
			ctx := t.Context()
			for _, bad := range []string{
				`{"version":0}`, `{"version":3}`,
				`{"version":1,"extra":true}`,
				`{"version":1,"version":1}`,
				`{"version":1} {"version":1}`,
				"version: 1\nextra: true",
				"version: 1\n---\nversion: 1",
			} {
				_, err := s.Import(ctx, admin, bad)
				status(t, err, 400)
			}
			const duplicate = `{"version":1,"shortcuts":[
 {"provider":"go","keyword":"test","name":"Test","url":"https://example.org/","aliases":["one"],"personal":true},
 {"provider":"go","keyword":"ONE","name":"One","url":"https://example.org/","personal":true}]}`
			counts, err := s.PreviewImport(ctx, guest, duplicate)
			status(t, err, 409)
			if counts.Shortcuts != 2 || !strings.Contains(err.Error(), "go/one") {
				t.Fatal("missing alias conflict", counts, err)
			}
			_, err = s.Import(ctx, admin, `{version: 1, providers: [{key: media, name: Media, enabled: true}]}`)
			check(t, err)
			_, err = s.Import(ctx, admin, `{"version":1,"shortcuts":[
 {"provider":"media","keyword":"photos","name":"Photos \ud83d\udcf7","url":"https:\/\/photos.example.org\/"}]}`)
			check(t, err)
			// Keep literal version 1 files independent of the current exporter.
			_, err = s.Import(ctx, admin, `version: 1
shortcuts:
  - id: old
    provider: media
    keyword: photos
    name: My photos
    url: https://personal.example.org/
    aliases: [album]
    personal: true
    favorite: true
    uses: 57
`)
			check(t, err)
			mine, err := s.ShortcutsPage(ctx, admin, "", MaxPageSize, 0)
			check(t, err)
			if len(mine) != 2 || !mine[0].Personal || !mine[0].Favorite || mine[0].Uses != 0 || mine[0].ID == "old" || mine[0].ID == "" {
				t.Fatalf("version 1 personal override: %+v", mine)
			}
			alias, err := s.Resolve(ctx, admin, "media", "album", false)
			check(t, err)
			if alias.URL != "https://personal.example.org/" {
				t.Fatalf("version 1 alias: %+v", alias)
			}
			items, err := s.ShortcutsPage(ctx, guest, "", MaxPageSize, 0)
			check(t, err)
			if len(items) != 1 || items[0].Name != "Photos 📷" || items[0].URL != "https://photos.example.org/" {
				t.Fatalf("unexpected imported shortcuts: %+v", items)
			}
		})
	}
}

func (s Store) Export(ctx context.Context, user auth.User) (Export, error) {
	var buf bytes.Buffer
	err := s.WriteExport(ctx, user, ExportOptions{Format: "json", Version: 2}, func(raw []byte) error {
		_, err := buf.Write(raw)
		return err
	})
	var result Export
	if err == nil {
		err = json.Unmarshal(buf.Bytes(), &result)
	}
	return result, err
}

func transferParts(t testing.TB, e Export, format string) []string {
	t.Helper()
	var parts []string
	files := exportWriter{format: format, version: e.Version, parts: true, emit: func(raw []byte) error {
		var file string
		check(t, json.Unmarshal(raw, &file))
		parts = append(parts, file)
		return nil
	}}
	for _, p := range e.Providers {
		check(t, files.add(p))
	}
	for _, item := range e.Shortcuts {
		check(t, files.add(item))
	}
	check(t, files.finish())
	return parts
}

func TestExportOmitsActivity(t *testing.T) {
	s := testStore(t, false)
	ctx := t.Context()
	for _, key := range []string{"shared", "mine"} {
		_, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: key, Name: key,
			URL: "https://example.org/", Personal: key == "mine", Favorite: true})
		check(t, err)
		_, err = s.Resolve(ctx, admin, "go", key, true)
		check(t, err)
	}
	s.WaitForVisits()
	for _, format := range []string{"json", "yaml"} {
		for _, version := range []int{1, 2} {
			for _, personal := range []bool{false, true} {
				for _, parts := range []bool{false, true} {
					opts := ExportOptions{Format: format, Version: version, PersonalOnly: personal, Parts: parts}
					var file bytes.Buffer
					check(t, s.WriteExport(ctx, admin, opts, func(raw []byte) error {
						if parts {
							var part string
							check(t, json.Unmarshal(raw, &part))
							file.WriteString(part)
						} else {
							file.Write(raw)
						}
						return nil
					}))
					got, err := readImport(admin, file.String())
					check(t, err)
					if personal {
						if len(got.Providers) != 0 || len(got.Shortcuts) != 1 || !got.Shortcuts[0].Personal {
							t.Fatalf("wrong personal scope: %+v", opts)
						}
					} else if len(got.Providers) != 1 || got.Providers[0].Uses != 0 || len(got.Shortcuts) != 2 {
						t.Fatalf("unexpected provider counts or scope: %+v", opts)
					}
					for _, item := range got.Shortcuts {
						if item.Uses != 0 || !item.Favorite {
							t.Fatalf("exported activity or lost favorite: %+v", opts)
						}
					}
				}
			}
		}
	}
	usage, err := s.Usage(ctx, admin)
	check(t, err)
	if usage.Providers["go"] != 1 || len(usage.Shortcuts) != 2 {
		t.Fatal("export changed stored counts")
	}
}

func TestStreamingExport(t *testing.T) {
	s := testStore(t, false)
	ctx := t.Context()
	var files int
	check(t, s.WriteExport(ctx, guest, ExportOptions{Format: "json", Version: 1, Parts: true}, func(raw []byte) error {
		files++
		if string(raw) != `"{\"version\":1,\"providers\":[],\"shortcuts\":[]}"` {
			t.Fatal("expected an empty version 1 file")
		}
		return nil
	}))
	if files != 1 {
		t.Fatalf("empty export sent %d files", files)
	}

	// The first file must be emitted before the unreadable last row is scanned.
	_, err := s.DB.Write.Exec(`WITH RECURSIVE seq(n) AS (VALUES(1) UNION ALL SELECT n+1 FROM seq WHERE n<300)
 INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags)
 SELECT 'item'||n,'go',printf('item%03d',n),'Item',$1,'[]','',CASE WHEN n=300 THEN 'invalid' ELSE '[]' END FROM seq`,
		"https://example.org/"+strings.Repeat("x", 4050))
	check(t, err)
	for _, parts := range []bool{false, true} {
		err = s.WriteExport(ctx, admin, ExportOptions{Format: "json", Version: 1, Parts: parts}, func(raw []byte) error {
			if len(raw)+len(`{"data":}`) > MaxImportBytes {
				t.Fatal("oversized first chunk")
			}
			return io.ErrClosedPipe
		})
		if err != io.ErrClosedPipe {
			t.Fatalf("export did not stop at the first write: %v", err)
		}
	}

	// The legacy download must remain one document across chunk boundaries.
	_, err = s.DB.Write.Exec("DELETE FROM shortcuts WHERE keyword > 'item020'")
	check(t, err)
	for _, format := range []string{"json", "yaml"} {
		var file bytes.Buffer
		chunks := 0
		check(t, s.WriteExport(ctx, admin, ExportOptions{Format: format, Version: 1}, func(raw []byte) error {
			chunks++
			_, err := file.Write(raw)
			return err
		}))
		var got Export
		if chunks < 2 || !decodeExport(file.String(), &got) || got.Version != 1 || len(got.Providers) != 1 || len(got.Shortcuts) != 20 {
			t.Fatalf("invalid streamed %s download", format)
		}
	}
}

func TestTransferParts(t *testing.T) {
	// The raw JSON fits but escaped quotes in the request push it over 1 MiB.
	e := Export{Version: 2}
	for i := range 234 {
		e.Shortcuts = append(e.Shortcuts, Shortcut{
			Provider: "go", Keyword: "key" + strconv.Itoa(i), Name: strings.Repeat("\"\\", 55), Icon: new("immich"),
			URL: "https://example.org/" + strings.Repeat("x", 3980), Personal: true,
		})
	}
	raw, err := json.Marshal(e)
	check(t, err)
	if len(raw) > MaxImportBytes {
		t.Fatal("fixture should fit before wrapping", len(raw))
	}
	parts := transferParts(t, e, "json")
	if len(parts) != 2 {
		t.Fatalf("got %d parts", len(parts))
	}
	n := 0
	for _, part := range parts {
		body, err := json.Marshal(map[string]string{"data": part})
		check(t, err)
		if len(body) > MaxImportBytes {
			t.Fatal("part too large", len(body))
		}
		f, err := readImport(guest, part)
		check(t, err)
		for _, item := range f.Shortcuts {
			if f.Version != 2 || item.Icon == nil || *item.Icon != "immich" || item.Keyword != e.Shortcuts[n].Keyword || item.Name != e.Shortcuts[n].Name || !item.Personal {
				t.Fatal("changed entry", n)
			}
			n++
		}
	}
	if n != len(e.Shortcuts) {
		t.Fatal(n)
	}
}

// Run the expensive end-to-end boundary checks explicitly with -benchtime=1x.
func BenchmarkTransfer(b *testing.B) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		for _, format := range []string{"json", "yaml"} {
			b.Run(name+"/"+format, func(b *testing.B) {
				payload := Export{Version: 2}
				for i := range maxImportEntries + 1 {
					payload.Providers = append(payload.Providers, Provider{Key: "p" + strconv.Itoa(i), Name: "P", Enabled: true})
				}
				for i := range 260 {
					payload.Shortcuts = append(payload.Shortcuts, Shortcut{
						Provider: "p10000", Icon: new("immich"), Keyword: "key" + strconv.Itoa(i), Name: "Photos \"📷\" \\ & <>",
						URL: "https://example.org/" + strings.Repeat("x", 3980), Personal: i%2 == 0, Favorite: true,
					})
				}
				for b.Loop() {
					s := testStore(b, postgres)
					parts := transferParts(b, payload, format)
					if len(parts) < 3 {
						b.Fatal("expected splits by entries and bytes")
					}
					for _, file := range parts {
						body, err := json.Marshal(map[string]string{"data": file})
						check(b, err)
						if len(body) > MaxImportBytes {
							b.Fatal("oversized request")
						}
						want, err := s.PreviewImport(b.Context(), admin, file)
						check(b, err)
						got, err := s.Import(b.Context(), admin, file)
						check(b, err)
						if got != want {
							b.Fatal("preview disagrees", got, want)
						}
					}
					got, err := s.Export(b.Context(), admin)
					check(b, err)
					if len(got.Providers) != len(payload.Providers)+1 || len(got.Shortcuts) != len(payload.Shortcuts) {
						b.Fatal("lost entries")
					}
					for _, item := range got.Shortcuts {
						if !item.Favorite || item.Icon == nil || *item.Icon != "immich" || item.Name != payload.Shortcuts[0].Name || item.URL != payload.Shortcuts[0].URL {
							b.Fatal("lost fields")
						}
					}
					other, err := s.Export(b.Context(), guest)
					check(b, err)
					if len(other.Shortcuts)+len(other.Providers) != 0 {
						b.Fatal("export leaked data")
					}
				}
			})
		}
	}
}

func TestIconTransfers(t *testing.T) {
	const original = `{"version":1,"providers":[{"key":"go","name":"Waystone","enabled":true}]}`
	const custom = `{"version":2,"providers":[{"key":"go","name":"Waystone","enabled":true,"icon":"generic-code"}]}`
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			ctx := t.Context()
			s := testStore(t, postgres)
			for _, bad := range []string{
				strings.Replace(custom, "2", "1", 1),
				`{"version":1,"shortcuts":[{"provider":"go","keyword":"img","name":"Test","url":"https://example.com","editVersion":null}]}`,
				`{"version":2,"providers":[{"key":"go","name":"Waystone","enabled":true,"editVersi\u006fn":null}]}`,
				`{"version":2,"shortcuts":[{"provider":"go","keyword":"img","name":"Test","url":"https://example.com","editVersion":1}]}`,
				strings.Replace(custom, "generic-code", "unknown", 1),
				`{"version":1,"shortcuts":[{"provider":"go","keyword":"img","name":"Test","url":"https://example.com","icon":null}]}`,
				`{"version":1,"providers":[{"key":"go","name":"Waystone","enabled":true,"ic\u006fn":null}]}`,
				"version: 1\nproviders: [{key: go, name: Waystone, enabled: true, icon: null}]",
				"version: 1\nshortcuts: [{provider: go, keyword: img, name: Test, url: 'https://example.com', icon: ~}]",
				"version: 1\nshortcuts: [{provider: go, keyword: img, name: Test, url: 'https://example.com', icon: immich}]",
				"version: 2\nshortcuts: [{provider: go, keyword: img, name: Test, url: 'https://example.com', icon: ../test}]",
			} {
				_, err := s.PreviewImport(ctx, admin, bad)
				status(t, err, 400)
				_, err = s.Import(ctx, admin, bad)
				status(t, err, 400)
			}
			_, err := s.Import(ctx, admin, custom)
			check(t, err)
			for _, same := range []string{original, custom} {
				counts, err := s.Import(ctx, admin, same)
				check(t, err)
				if counts.Providers != 0 {
					t.Fatal("replaced a customized default provider")
				}
			}
			conflict := strings.Replace(custom, "generic-code", "immich", 1)
			_, err = s.PreviewImport(ctx, admin, conflict)
			status(t, err, 409)
			_, err = s.Import(ctx, admin, conflict)
			status(t, err, 409)
			_, err = s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Name: "Photos", Keyword: "photos", URL: "https://photos.example.org", Icon: new("immich"), Favorite: true})
			check(t, err)
			for _, format := range []string{"json", "yaml"} {
				for _, version := range []int{1, 2} {
					var file bytes.Buffer
					check(t, s.WriteExport(ctx, admin, ExportOptions{Format: format, Version: version}, func(raw []byte) error {
						_, err := file.Write(raw)
						return err
					}))
					target := testStore(t, postgres)
					want, err := target.PreviewImport(ctx, admin, file.String())
					check(t, err)
					got, err := target.Import(ctx, admin, file.String())
					check(t, err)
					ps, err := target.Providers(ctx)
					check(t, err)
					items, err := target.ShortcutsPage(ctx, guest, "", MaxPageSize, 0)
					check(t, err)
					if got != want || got != (Counts{1, 1}) || len(items) != 1 || items[0].Favorite {
						t.Fatal("preview or visibility mismatch", got, want, items)
					}
					if version == 1 {
						if strings.Contains(file.String(), "icon") || ps[0].Icon != nil || items[0].Icon != nil {
							t.Fatal("legacy export contained an icon")
						}
					} else if ps[0].Icon == nil || *ps[0].Icon != "generic-code" || items[0].Icon == nil || *items[0].Icon != "immich" {
						t.Fatal("lost icons", format)
					}
				}
			}
		})
	}
}

func TestImportRejectsHugeMappings(t *testing.T) {
	repeat := func(entry func(int) string) string {
		keys := make([]string, 4000)
		for i := range keys {
			keys[i] = entry(i)
		}
		return "{" + strings.Join(keys, ",") + "}"
	}
	same := repeat(func(int) string { return "a" })
	different := repeat(func(i int) string { return "a" + strconv.Itoa(i) })
	for name, data := range map[string]string{
		"same keys":       same,
		"different keys":  different,
		"nested":          "version: 2\nshortcuts: [" + same + "]",
		"second document": "version: 2\n---\n" + same,
	} {
		t.Run(name, func(t *testing.T) {
			var before, after runtime.MemStats
			runtime.ReadMemStats(&before)
			if decodeExport(data, new(Export)) {
				t.Fatal("accepted")
			}
			runtime.ReadMemStats(&after)
			if used := (after.TotalAlloc - before.TotalAlloc) >> 20; used > 50 {
				t.Fatalf("used %d MB for a file of %d bytes", used, len(data))
			}
		})
	}
}
