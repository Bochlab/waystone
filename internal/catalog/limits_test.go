package catalog

import (
	"reflect"
	"strings"
	"testing"
)

func TestImportSize(t *testing.T) {
	_, err := (Store{}).Import(t.Context(), guest, strings.Repeat(" ", MaxImportBytes+1))
	status(t, err, 413)
}

func TestCatalogLimits(t *testing.T) {
	for name, postgres := range map[string]bool{"SQLite": false, "PostgreSQL": true} {
		t.Run(name+"/Quota", func(t *testing.T) { exerciseQuota(t, testStore(t, postgres)) })
		t.Run(name+"/Pages", func(t *testing.T) { exercisePages(t, testStore(t, postgres)) })
		t.Run(name+"/Suggestions", func(t *testing.T) { exerciseSuggestions(t, testStore(t, postgres)) })
	}
}

func exerciseQuota(t *testing.T, s Store) {
	ctx := t.Context()
	// Leave one slot on each account and include entries from before the cap.
	_, err := s.DB.Write.Exec(`WITH RECURSIVE seq(n) AS (SELECT 1 UNION ALL SELECT n+1 FROM seq WHERE n<999)
 INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags,owner)
 SELECT id||n,'go','old'||n,'Old','https://old.example.org','[]','','[]',id FROM users CROSS JOIN seq`)
	check(t, err)
	const tooMany = `{"version":1,"shortcuts":[
 {"provider":"go","keyword":"one","name":"One","url":"https://one.example.org","personal":true},
 {"provider":"go","keyword":"two","name":"Two","url":"https://two.example.org","personal":true}]}`
	_, err = s.PreviewImport(ctx, guest, tooMany)
	status(t, err, 409)
	_, err = s.Import(ctx, guest, tooMany)
	status(t, err, 409)
	items, err := s.ShortcutsPage(ctx, guest, "", MaxPageSize, MaxPageSize)
	check(t, err)
	if len(items) != 999-MaxPageSize {
		t.Fatalf("partial import left %d entries on the second page", len(items))
	}

	done := make(chan error, 2)
	for _, k := range []string{"one", "two"} {
		go func() {
			_, err := s.SaveShortcut(ctx, guest, "", Shortcut{Provider: "go", Keyword: k, Name: k, URL: "https://example.org/", Personal: true})
			done <- err
		}()
	}
	a, b := <-done, <-done
	if a != nil {
		a, b = b, a
	}
	check(t, a)
	status(t, b, 409)
	backup, err := s.Export(ctx, guest)
	check(t, err)
	if len(backup.Shortcuts) != personalLimit {
		t.Fatalf("exported %d entries", len(backup.Shortcuts))
	}
	_, err = s.SaveShortcut(ctx, guest, items[0].ID, items[0])
	check(t, err)

	item := Shortcut{Provider: "go", Keyword: "extra", Name: "Extra", URL: "https://extra.example.org/", Personal: true}
	own, err := s.SaveShortcut(ctx, admin, "", item)
	check(t, err)
	item.Personal = false
	item.Keyword = "shared"
	shared, err := s.SaveShortcut(ctx, admin, "", item)
	check(t, err)
	shared.Personal = true
	_, err = s.SaveShortcut(ctx, admin, shared.ID, shared)
	status(t, err, 409)
	_, err = s.SaveShortcut(ctx, guest, shared.ID, shared)
	status(t, err, 404)

	// Simulate an older database that already exceeds the cap.
	_, err = s.DB.Write.Exec(`INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags,owner)
 VALUES('legacy','go','legacy','Old','https://old.example.org','[]','','[]','adam')`)
	check(t, err)
	own.Name = "Edited"
	own, err = s.SaveShortcut(ctx, admin, own.ID, own)
	check(t, err)
	own.Personal = false
	_, err = s.SaveShortcut(ctx, admin, own.ID, own)
	check(t, err)
	_, err = s.SaveShortcut(ctx, admin, shared.ID, shared)
	status(t, err, 409)
	check(t, s.DeleteShortcut(ctx, admin, "legacy"))
	_, err = s.SaveShortcut(ctx, admin, shared.ID, shared)
	check(t, err)
}

func exercisePages(t *testing.T, s Store) {
	ctx := t.Context()
	for _, key := range []string{"a", "b", "c", "d", "e"} {
		item := Shortcut{Provider: "go", Name: "Café", Keyword: key, URL: "https://example.org/", Aliases: []string{"alias-" + key}}
		if key != "b" {
			item.Tags = []string{"blue"}
		}
		_, err := s.SaveShortcut(ctx, admin, "", item)
		check(t, err)
		if key == "c" {
			item.Personal = true
			_, err = s.SaveShortcut(ctx, guest, "", item)
			check(t, err)
		}
	}
	for query, want := range map[string]int{"": 6, "  ": 6, "aLias- CAFÉ blue": 5} {
		all, err := s.ShortcutsPage(ctx, guest, query, MaxPageSize, 0)
		check(t, err)
		var got []Shortcut
		for offset := 0; ; offset += 2 {
			page, err := s.ShortcutsPage(ctx, guest, query, 2, offset)
			check(t, err)
			if len(page) > 2 || offset > len(all) {
				t.Fatal("invalid page", offset, page)
			}
			got = append(got, page...)
			if len(page) < 2 {
				break
			}
		}
		if len(got) != want || !reflect.DeepEqual(got, all) {
			t.Fatalf("paged results for %q differ from full directory", query)
		}
	}
	// A stale discovered entry and its replacement can have identical sort keys.
	_, err := s.DB.Write.Exec(`INSERT INTO shortcuts(id,provider,keyword,name,url,aliases,category,tags,source,stale)
 VALUES ('z2','go','z','Old','https://old.example.org','[]','','[]','docker',TRUE),
        ('z1','go','z','Current','https://current.example.org','[]','','[]','',FALSE)`)
	check(t, err)
	for i, id := range []string{"z1", "z2"} {
		page, err := s.ShortcutsPage(ctx, guest, "", 1, 6+i)
		check(t, err)
		if len(page) != 1 || page[0].ID != id {
			t.Fatalf("wanted %s at offset %d, got %v", id, 6+i, page)
		}
	}
	all, err := s.ShortcutsPage(ctx, guest, "", MaxPageSize, 0)
	check(t, err)
	for i, item := range all {
		next, err := s.ShortcutsAfter(ctx, guest, item.ID, 2)
		check(t, err)
		if !reflect.DeepEqual(next, all[i+1:min(i+3, len(all))]) {
			t.Fatalf("cursor skipped entry after %d", i)
		}
		if item.Personal {
			_, err = s.ShortcutsAfter(ctx, admin, item.ID, 2)
			status(t, err, 409)
		}
	}
	for _, bounds := range [][2]int{{0, 0}, {-1, 0}, {MaxPageSize + 1, 0}, {2, -1}} {
		_, err := s.ShortcutsPage(ctx, guest, "", bounds[0], bounds[1])
		status(t, err, 400)
	}
}

func exerciseSuggestions(t *testing.T, s Store) {
	ctx := t.Context()
	for _, key := range []string{"labs", "laby", "labx", "labz", "labc", "labd", "lag", "other"} {
		item := Shortcut{Provider: "go", Keyword: key, Name: key, URL: "https://example.org/"}
		if key == "other" {
			item.Aliases = []string{"labalias"}
		}
		_, err := s.SaveShortcut(ctx, admin, "", item)
		check(t, err)
	}
	for _, key := range []string{"lag", "lag", "labz", "other"} {
		_, err := s.Resolve(ctx, guest, "go", key, true)
		check(t, err)
	}
	s.WaitForVisits()
	res, err := s.Resolve(ctx, guest, "go", "lab", false)
	check(t, err)
	var got []string
	for _, item := range res.Suggestions {
		got = append(got, item.Keyword)
	}
	if !reflect.DeepEqual(got, []string{"labz", "other", "labc", "labd", "labs"}) {
		t.Fatalf("unexpected suggestions %v", got)
	}
	// An exact, incomplete command takes priority over popular prefixes,
	// even through an alias when a personal shortcut shadows the main name.
	link, err := s.SaveShortcut(ctx, admin, "", Shortcut{Provider: "go", Keyword: "lab", Name: "Lab",
		Aliases: []string{"code"}, URL: "https://example.org/{1}/{2}"})
	check(t, err)
	for _, word := range []string{"lab", "code", "cod"} {
		if word == "code" {
			_, err = s.SaveShortcut(ctx, guest, "", Shortcut{Provider: "go", Keyword: "lab", Personal: true,
				Name: "Mine", URL: "https://mine.example.org/"})
			check(t, err)
		}
		result, err := s.Preview(ctx, guest, "go", word+" bochlab", new(1))
		check(t, err)
		if len(result.Suggestions) != 1 || result.Suggestions[0].ID != link.ID {
			t.Fatal("missing suggestion for", word, result)
		}
		if word != "lab" && result.Suggestions[0].Alias != "code" {
			t.Fatal("suggestion must use the available alias", result.Suggestions[0])
		}
	}
	for _, item := range []Shortcut{
		{Keyword: "a-long-prefix-match"},
		{Keyword: "unrelated-name", Aliases: []string{"a-long-alias"}},
	} {
		item.Provider, item.Name, item.URL = "go", item.Keyword, "https://example.org/"
		_, err := s.SaveShortcut(ctx, admin, "", item)
		check(t, err)
	}
	// A personal alias in another provider cannot shadow a suggestion here.
	_, err = s.SaveProvider(ctx, admin, "", Provider{Key: "lab", Name: "Lab", Enabled: true})
	check(t, err)
	_, err = s.SaveShortcut(ctx, guest, "", Shortcut{Provider: "lab", Keyword: "mine", Name: "Mine",
		URL: "https://example.org/", Personal: true, Aliases: []string{"a-long-prefix-match"}})
	check(t, err)
	res, err = s.Resolve(ctx, guest, "go", "a-long", false)
	check(t, err)
	if len(res.Suggestions) != 2 || res.Suggestions[0].Keyword != "a-long-prefix-match" || res.Suggestions[1].Keyword != "unrelated-name" {
		t.Fatal("long prefix or alias omitted", res.Suggestions)
	}
}
