package catalog

import "testing"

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

func TestImportFormats(t *testing.T) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name, func(t *testing.T) {
			s := testStore(t, postgres)
			ctx := t.Context()
			for _, bad := range []string{
				`{"version":1,"extra":true}`,
				`{"version":1,"version":1}`,
				`{"version":1} {"version":1}`,
				"version: 1\nextra: true",
				"version: 1\n---\nversion: 1",
			} {
				_, err := s.Import(ctx, admin, bad)
				status(t, err, 400)
			}
			_, err := s.Import(ctx, admin, `{version: 1, providers: [{key: media, name: Media, enabled: true}]}`)
			check(t, err)
			_, err = s.Import(ctx, admin, `{"version":1,"shortcuts":[
 {"provider":"media","keyword":"photos","name":"Photos \ud83d\udcf7","url":"https:\/\/photos.example.org\/"}]}`)
			check(t, err)
			items, err := s.ShortcutsPage(ctx, guest, "", MaxPageSize, 0)
			check(t, err)
			if len(items) != 1 || items[0].Name != "Photos 📷" || items[0].URL != "https://photos.example.org/" {
				t.Fatalf("unexpected imported shortcuts: %+v", items)
			}
		})
	}
}
