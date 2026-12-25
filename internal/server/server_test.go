package server

import (
	"bytes"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"testing/fstest"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/testdb"
)

func clearAuthConfig(t *testing.T) {
	t.Helper()
	for _, k := range []string{"WAYSTONE_OIDC_ISSUER", "WAYSTONE_OIDC_CLIENT_ID", "WAYSTONE_OIDC_CLIENT_SECRET", "WAYSTONE_OIDC_ADMIN_GROUP", "WAYSTONE_SETUP_KEY", "WAYSTONE_TRUSTED_PROXIES"} {
		t.Setenv(k, "")
	}
}

func exercise(t *testing.T, dsn string) {
	t.Helper()
	clearAuthConfig(t)
	db, err := catalog.Open(t.Context(), t.TempDir(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, err := auth.New(t.Context(), db.Read, db.Write, "")
	if err != nil {
		t.Fatal(err)
	}
	assets := fstest.MapFS{
		"index.html":    {Data: []byte("Waystone UI")},
		"assets/app.js": {Data: []byte("app")},
	}
	store := catalog.NewStore(db)
	defer store.WaitForVisits()
	handler, err := New(a, store, assets, &discovery.Service{}, Config{Version: "test", MCP: true, Metrics: true})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(handler)
	defer ts.Close()
	client := ts.Client()
	client.Timeout = 5 * time.Second
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.Jar, _ = cookiejar.New(nil)
	token, account := "", ""
	request := func(method, path, body string, status int) string {
		t.Helper()
		r, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Accept", "application/json, text/event-stream")
		r.Header.Set("X-Waystone-Account", account)
		if path == "/mcp" {
			r.Header.Set("MCP-Protocol-Version", "2025-11-25")
		}
		if method == "POST" || method == "PUT" {
			r.Header.Set("Content-Type", "application/json")
		}
		if token != "" {
			r.Header.Set("Authorization", "Bearer "+token)
		}
		res, err := client.Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer res.Body.Close()
		data, err := io.ReadAll(res.Body)
		if err != nil {
			t.Fatal(err)
		}
		if res.StatusCode != status {
			t.Fatalf("%s %s got %d want %d, %s", method, path, res.StatusCode, status, data)
		}
		if res.Header.Get("Referrer-Policy") != "no-referrer" {
			t.Fatal("missing referrer policy")
		}
		if status == 302 {
			if res.Header.Get("Cache-Control") != "no-store" {
				t.Fatal("cacheable redirect")
			}
			return res.Header.Get("Location")
		}
		return string(data)
	}
	get := func(path string, status int) string { t.Helper(); return request("GET", path, "", status) }
	get("/readyz", 200)
	get("/assets/", 404)
	get("/assets/missing.js", 404)
	if get("/assets/app.js", 200) != "app" {
		t.Fatal("missing frontend asset")
	}
	get("/api/export/personal", 401)
	get("/api/usage", 401)
	get("/api/icons", 401)
	get("/api/discovery", 401)
	get("/api/metrics", 401)
	get("/api/diagnostics", 401)
	get("/api/shortcuts", 401)
	if !strings.HasPrefix(get("/s/go?q=nas", 302), "/?next=") {
		t.Fatal("missing login return")
	}
	request("POST", "/api/setup", "null", 400)
	request("POST", "/api/setup", "{} {}", 400)
	request("POST", "/api/setup", `{"username":"`+strings.Repeat("a", 128<<10)+`"}`, 413)
	request("POST", "/api/setup", `{"username":"admin","password":"local-test-pass","anonymous":true}`, 204)
	request("POST", "/api/import", `{"data":"`+strings.Repeat(" ", catalog.MaxImportBytes)+`"}`, 413)
	request("POST", "/api/import?preview=true", `{"data":"version: 1"}`, 400)
	request("POST", "/api/import", `{"data":"version: 1"}`, 200)
	request("POST", "/api/import/preview", `{"data":"version: 1`+strings.Repeat(" ", 129<<10)+`"}`, 200)
	account = "different-account"
	get("/api/export?parts=true", 409)
	request("POST", "/api/import", `{"data":"version: 1"}`, 409)
	request("POST", "/api/shortcuts", "{}", 409)
	get("/api/usage", 409)
	get("/api/shortcuts", 409)
	get("/api/resolve?provider=go&q=photos", 409)
	account = ""
	dbName := "SQLite"
	if dsn != "" {
		dbName = "PostgreSQL"
		if db.Stats().MaxOpenConnections != 8 {
			t.Fatal("PostgreSQL should retain its eight-connection budget")
		}
	} else if db.Write.Stats().MaxOpenConnections != 1 {
		t.Fatal("SQLite needs a single writer")
	}
	if db.Read == db.Write {
		t.Fatal("saturated writers must leave connections available for redirects")
	}
	var session auth.Session
	if err := json.Unmarshal([]byte(get("/api/session", 200)), &session); err != nil || !session.MCP || session.DirectoryRevision == "" || session.UsageRevision == "" {
		t.Fatal("missing configured MCP or directory revision")
	}
	info := get("/api/diagnostics", 200)
	for _, text := range []string{"Database " + dbName + " (ready)", "Local sign-in true", "Anonymous resolution true", "MCP true", "OpenID Connect false", "Discovery disabled"} {
		if !strings.Contains(info, text) {
			t.Fatal("missing diagnostic field", text)
		}
	}
	if strings.TrimSpace(get("/api/discovery", 200)) != "[]" {
		t.Fatal("disabled discovery should return an empty list")
	}
	if strings.TrimSpace(request("POST", "/api/discovery/sync", "{}", 200)) != "[]" {
		t.Fatal("syncing without sources should do nothing")
	}
	var shared catalog.Shortcut
	if err := json.Unmarshal([]byte(request("POST", "/api/shortcuts", `{"name":"NAS","keyword":"nas","url":"http://storage.local","aliases":["files"]}`, 200)), &shared); err != nil {
		t.Fatal(err)
	}
	request("POST", "/api/shortcuts", `{"name":"Lab","keyword":"lab","url":"http://lab.local","personal":true}`, 200)
	for _, query := range []string{"limit=0", "limit=501", "limit=a", "offset=-1", "offset=a", "after=", "after=x&q=nas", "after=x&offset=0"} {
		get("/api/shortcuts?"+query, 400)
	}
	if page := get("/api/shortcuts?limit=1&offset=1", 200); strings.Contains(page, "lab.local") || !strings.Contains(page, "storage.local") {
		t.Fatal("unexpected REST page")
	}
	request("POST", "/api/shortcuts", `{"name":"Bad","keyword":"bad","url":"javascript:alert(1)"}`, 400)
	request("POST", "/api/providers", `{"name":"GitHub","key":"git","template":"https://git.example/search?q={q}"}`, 200)
	// Saved site-search templates must keep working across upgrades.
	for path, want := range map[string]string{
		"/s/go?q=files":               "http://storage.local",
		"/s/go?q=NAS":                 "http://storage.local",
		"/s/git?q=a+%26+b":            "https://git.example/search?q=a%20%26%20b",
		"/s/git?q=caf%C3%A9%20%2B%23": "https://git.example/search?q=caf%C3%A9%20%2B%23",
	} {
		if got := get(path, 302); got != want {
			t.Fatalf("%s redirected to %q, want %q", path, got, want)
		}
	}
	// A writer holds the provider lock until after the browser receives its 302.
	store.WaitForVisits()
	tx, err := db.Write.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	if _, err = tx.Exec("UPDATE providers SET uses=uses WHERE id='go'"); err != nil {
		t.Fatal(err)
	}
	if get("/s/go?q=nas", 302) != "http://storage.local" {
		t.Fatal("redirect blocked by writer")
	}
	if err = tx.Rollback(); err != nil {
		t.Fatal(err)
	}
	store.WaitForVisits()
	preview := get("/api/resolve?provider=go&q=NA+other+words", 200)
	if !strings.Contains(preview, "storage.local") || !strings.Contains(preview, `"missingKeyword":"na"`) {
		t.Fatal("missing suggestion or normalized keyword")
	}
	for _, limit := range []string{"0", "-1", "51", "all"} {
		get("/api/resolve?provider=go&q=na&limit="+limit, 400)
	}
	var one catalog.Resolution
	if err := json.Unmarshal([]byte(get("/api/resolve?provider=go&q=la&limit=1", 200)), &one); err != nil || len(one.Suggestions) != 1 {
		t.Fatal("expected a single suggestion", err, one)
	}
	if !strings.Contains(get("/api/export?format=yaml", 200), "storage.local") {
		t.Fatal("export")
	}
	get("/api/export?version=3", 400)
	request("POST", "/api/providers", `{"key":"bad","name":"Bad","icon":"../github"}`, 400)
	request("POST", "/api/shortcuts", `{"name":"Bad","keyword":"bad","url":"https://example.com","icon":"https://example.com/logo.svg"}`, 400)
	const member = `{"username":"reader","password":"local-member-pass"}`
	var reader auth.User
	if err := json.Unmarshal([]byte(request("POST", "/api/users", member, 201)), &reader); err != nil {
		t.Fatal(err)
	}
	ownerJar := client.Jar
	client.Jar, _ = cookiejar.New(nil)
	request("POST", "/api/login", member, 204)
	if !strings.Contains(get("/api/icons", 200), `"proxmox":{"name":"Proxmox VE"`) {
		t.Fatal("missing application catalog")
	}
	const mine = `"name":"Mine","keyword":"nas","url":"https://private.example","personal":true,"favorite":true}`
	var private catalog.Shortcut
	if err := json.Unmarshal([]byte(request("POST", "/api/shortcuts", `{"icon":"generic-storage",`+mine, 200)), &private); err != nil {
		t.Fatal(err)
	}
	if saved := request("PUT", "/api/shortcuts/"+private.ID, "{"+mine, 200); !strings.Contains(saved, `"icon":"generic-storage"`) {
		t.Fatal("older client cleared an icon")
	}
	if strings.Contains(get("/api/export", 200), `"icon"`) || !strings.Contains(get("/api/export?version=2&parts=true", 200), "generic-storage") {
		t.Fatal("wrong export version")
	}
	request("PUT", "/api/providers/go", `{"name":"Waystone","key":"go","icon":"github"}`, 403)
	checkReadOnly := func(owner, id, own, hidden string) string {
		t.Helper()
		var issued struct{ Token string }
		if err := json.Unmarshal([]byte(request("POST", "/api/tokens", `{"name":"lookup","readOnly":true}`, 201)), &issued); err != nil || issued.Token == "" {
			t.Fatal("read-only token")
		}
		token = issued.Token
		defer func() { token = "" }()
		store.WaitForVisits()
		before := store.Revision(owner)
		for _, result := range []string{
			get("/api/shortcuts?q=nas", 200), get("/api/resolve?provider=go&q=nas", 200),
			request("POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"tools/call","params":{"name":"search_shortcuts","arguments":{"query":"nas"}}}`, 200),
			request("POST", "/mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"resolve_shortcut","arguments":{"provider":"go","query":"nas"}}}`, 200),
		} {
			if !strings.Contains(result, own) || strings.Contains(result, hidden) {
				t.Fatal("wrong read-only visibility", result)
			}
		}
		get("/s/go?q=nas", 403)
		request("POST", "/api/shortcuts", "{"+mine, 403)
		request("PUT", "/api/shortcuts/"+id, "{"+mine, 403)
		request("DELETE", "/api/shortcuts/"+id, "", 403)
		request("PUT", "/api/shortcuts/"+id+"/favorite", `{"favorite":false}`, 403)
		request("PUT", "/api/providers/go", `{"key":"go","name":"Blocked"}`, 403)
		request("DELETE", "/api/providers/go", "", 403)
		request("POST", "/api/discovery/sync", "{}", 403)
		request("POST", "/api/import", `{"data":"version: 1"}`, 403)
		request("POST", "/api/import/preview", `{"data":"version: 1"}`, 200)
		for _, params := range []string{
			`{"name":"create_shortcut","arguments":{"provider":"go","name":"Blocked","url":"https://example.org","keyword":"blocked","personal":true}}`,
			`{"name":"update_shortcut","arguments":{"id":"` + id + `","provider":"go","name":"Blocked","url":"https://example.org","keyword":"blocked","personal":true}}`,
			`{"name":"save_provider","arguments":{"key":"lab","name":"Blocked","enabled":true,"template":""}}`,
			`{"name":"delete_provider","arguments":{"id":"go"}}`,
		} {
			reply := request("POST", "/mcp", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":`+params+`}`, 200)
			if !strings.Contains(reply, `"isError":true`) || !strings.Contains(reply, "read-only") {
				t.Fatal(reply)
			}
		}
		store.WaitForVisits()
		if store.Revision(owner) != before {
			t.Fatal("read-only token changed directory or visits")
		}
		return issued.Token
	}
	memberToken := checkReadOnly(reader.ID, private.ID, private.URL, "lab.local")
	for _, format := range []string{"yaml", "json"} {
		var parts []string
		raw := get("/api/export?parts=true&format="+format, 200)
		if err := json.Unmarshal([]byte(raw), &parts); err != nil || len(parts) != 1 || !strings.Contains(parts[0], private.URL) || strings.Contains(raw, "storage.local") || strings.Contains(raw, "lab.local") {
			t.Fatal("wrong export visibility")
		}
		body, _ := json.Marshal(map[string]string{"data": parts[0]})
		if detail := request("POST", "/api/import/preview", string(body), 409); !strings.Contains(detail, "go/nas") {
			t.Fatal("missing import conflict")
		}
	}
	memberJar := client.Jar
	client.Jar = ownerJar
	for _, format := range []string{"json", "yaml"} {
		for _, version := range []string{"1", "2"} {
			var parts []string
			raw := get("/api/export/personal?parts=true&format="+format+"&version="+version, 200)
			if json.Unmarshal([]byte(raw), &parts) != nil || len(parts) != 1 || !strings.Contains(parts[0], "lab.local") ||
				strings.Contains(raw, "storage.local") || strings.Contains(raw, private.URL) || strings.Contains(raw, "editVersion") {
				t.Fatal("wrong personal export")
			}
			// Import into another account under an existing provider.
			counts, err := store.Import(t.Context(), reader, parts[0])
			if err != nil || counts != (catalog.Counts{Shortcuts: 1}) {
				t.Fatal(counts, err)
			}
			links, err := store.ShortcutsPage(t.Context(), reader, "lab.local", 2, 0)
			if err != nil || len(links) != 1 || !links[0].Personal || links[0].Uses != 0 {
				t.Fatal(links, err)
			}
			if err = store.DeleteShortcut(t.Context(), reader, links[0].ID); err != nil {
				t.Fatal(err)
			}
		}
	}
	adminToken := checkReadOnly(session.User.ID, shared.ID, shared.URL, private.URL)
	var tokens []struct {
		ID       string
		ReadOnly bool
	}
	if json.Unmarshal([]byte(get("/api/tokens", 200)), &tokens) != nil || len(tokens) != 1 || !tokens[0].ReadOnly {
		t.Fatal("token metadata")
	}
	request("DELETE", "/api/tokens/"+tokens[0].ID, "", 204)
	token = adminToken
	get("/api/shortcuts", 401)
	request("POST", "/mcp", "{}", 401)
	token = ""
	if strings.Contains(get("/api/export?version=2", 200), "generic-storage") || strings.Contains(get("/api/shortcuts", 200), "generic-storage") {
		t.Fatal("personal icon leaked to administrator")
	}
	request("PUT", "/api/shortcuts/"+private.ID, `{"icon":"github",`+mine, 404)
	path := "/api/users/" + reader.ID + "/suspension"
	request("PUT", path, `{"suspended":true}`, 204)
	if strings.Contains(get("/api/export", 200), private.URL) || !strings.Contains(get("/api/users", 200), `"suspended":true`) {
		t.Fatal("suspension exposed private data or missing status")
	}
	client.Jar = memberJar
	get("/api/shortcuts", 401)
	request("POST", "/api/login", member, 401)
	if get("/s/go?q=nas", 302) != "http://storage.local" {
		t.Fatal("suspended session used a personal override")
	}
	token = memberToken
	get("/api/shortcuts", 401)
	request("POST", "/mcp", "{}", 401)
	token = ""
	client.Jar = ownerJar
	request("PUT", path, `{"suspended":false}`, 204)
	client.Jar = memberJar
	get("/api/shortcuts", 401)
	token = memberToken
	request("POST", "/mcp", "{}", 401)
	token = ""
	request("POST", "/api/login", member, 204)
	if list := get("/api/shortcuts", 200); !strings.Contains(list, private.ID) || !strings.Contains(list, "generic-storage") || !strings.Contains(list, `"favorite":true`) || get("/s/go?q=nas", 302) != private.URL {
		t.Fatal("personal favorite or override lost on reactivation")
	}
	request("PUT", "/api/shortcuts/"+private.ID, `{"icon":"",`+mine, 200)
	if strings.Contains(get("/api/shortcuts", 200), "generic-storage") {
		t.Fatal("icon reset lost")
	}
	request("DELETE", "/api/shortcuts/"+private.ID, "", 204)
	client.Jar = ownerJar
	request("POST", "/mcp", "{}", 401)
	raw := request("POST", "/api/tokens", `{"name":"test"}`, 201)
	var out struct{ Token string }
	if json.Unmarshal([]byte(raw), &out) != nil || out.Token == "" {
		t.Fatal("token creation")
	}
	request("POST", "/api/logout", "{}", 204)
	get("/api/shortcuts", 401)
	if get("/s/go?q=nas", 302) != "http://storage.local" || get("/s/go?q=lab", 200) != "Waystone UI" {
		t.Fatal("anonymous resolution")
	}
	preview = get("/api/resolve?provider=go&q=na", 200)
	if strings.Contains(preview, "storage.local") || strings.Contains(preview, "missingKeyword") {
		t.Fatal("anonymous suggestions")
	}
	request("POST", "/api/login", member, 204)
	get("/api/discovery", 403)
	request("POST", "/api/discovery/sync", "{}", 403)
	get("/api/metrics", 403)
	get("/api/diagnostics", 403)
	request("POST", "/api/logout", "{}"+strings.Repeat(" ", 128<<10), 413)
	request("POST", "/api/logout", `{"unexpected":true}`, 400)
	get("/api/shortcuts", 200)
	request("POST", "/api/logout", "{}"+strings.Repeat(" ", (128<<10)-2), 204)
	get("/api/shortcuts", 401)
	token = out.Token
	get("/api/shortcuts", 200)
	request("POST", "/api/users", "{}", 403)
	rpc := func(method, params string) string {
		t.Helper()
		result := request("POST", "/mcp", `{"jsonrpc":"2.0","id":1,"method":"`+method+`","params":`+params+`}`, 200)
		if strings.Contains(result, `"error":`) || strings.Contains(result, `"isError":true`) {
			t.Fatal(result)
		}
		return result
	}
	rpc("initialize", `{"protocolVersion":"2025-11-25","clientInfo":{"name":"test","version":"1"},"capabilities":{}}`)
	if !strings.Contains(rpc("tools/list", "{}"), "resolve_shortcut") {
		t.Fatal("MCP tools")
	}
	call := func(name, args string) string {
		t.Helper()
		data := rpc("tools/call", `{"name":"`+name+`","arguments":`+args+`}`)
		// Clients using the 2025 protocol reject non-object structuredContent.
		var reply struct {
			Result struct {
				Content           []struct{ Text string }
				StructuredContent map[string]json.RawMessage
			}
		}
		if err := json.Unmarshal([]byte(data), &reply); err != nil {
			t.Fatalf("%s: %v", name, err)
		}
		if len(reply.Result.Content) != 1 || !json.Valid([]byte(reply.Result.Content[0].Text)) {
			t.Fatalf("%s: missing JSON text result", name)
		}
		return reply.Result.Content[0].Text
	}
	if !strings.Contains(call("list_icons", "{}"), "Proxmox VE") {
		t.Fatal("missing MCP icon catalog")
	}
	invalidIcon := request("POST", "/mcp", `{"jsonrpc":"2.0","id":2,"method":"tools/call","params":{"name":"create_shortcut","arguments":{"provider":"go","keyword":"bad","name":"Bad","url":"https://example.org","personal":true,"icon":"unknown"}}}`, 200)
	if !strings.Contains(invalidIcon, `"isError":true`) || !strings.Contains(invalidIcon, "Unknown icon") {
		t.Fatal("MCP accepted an unknown icon")
	}
	call("create_shortcut", `{"icon":"generic-cloud","provider":"go","name":"Argo CD","url":"https://argo.local","keyword":"argo","personal":true}`)
	if page := call("list_shortcuts", `{"limit":1,"offset":1}`); !strings.Contains(page, "lab.local") || strings.Contains(page, "argo.local") {
		t.Fatal("unexpected MCP directory page")
	}
	if page := call("search_shortcuts", `{"query":"local","limit":1,"offset":1}`); !strings.Contains(page, "lab.local") || strings.Contains(page, "argo.local") {
		t.Fatal("unexpected MCP search page")
	}
	if !strings.Contains(call("search_shortcuts", `{"query":"argo"}`), "argo.local") {
		t.Fatal("search")
	}
	if !strings.Contains(call("resolve_shortcut", `{"provider":"go","query":"argo"}`), "argo.local") {
		t.Fatal("resolution")
	}
	preview = call("resolve_shortcut", `{"provider":"go","query":"Argoz other words"}`)
	if !strings.Contains(preview, `"missingKeyword":"argoz"`) || !strings.Contains(preview, "argo.local") {
		t.Fatal("missing MCP suggestion or normalized keyword")
	}
	preview = call("resolve_shortcut", `{"provider":"go","query":"la","limit":1}`)
	if json.Unmarshal([]byte(preview), &one) != nil || len(one.Suggestions) != 1 || one.Suggestions[0].Keyword != "lab" {
		t.Fatal("unexpected MCP suggestion limit", preview)
	}
	for _, result := range []string{
		get("/api/resolve?provider=go&q=file&limit=1", 200),
		call("resolve_shortcut", `{"provider":"go","query":"file","limit":1}`),
	} {
		var reply catalog.Resolution
		if json.Unmarshal([]byte(result), &reply) != nil || len(reply.Suggestions) != 1 ||
			reply.Suggestions[0].Keyword != "nas" || reply.Suggestions[0].Alias != "files" {
			t.Fatal("missing alias correction", result)
		}
	}
	const search = "https://git.example/search?q=two%20words"
	if !strings.Contains(get("/api/resolve?provider=git&q=two+words", 200), search) ||
		!strings.Contains(call("resolve_shortcut", `{"provider":"git","query":"two words"}`), search) {
		t.Fatal("provider fallback preview")
	}
	var created []catalog.Shortcut
	if json.Unmarshal([]byte(get("/api/shortcuts?q=argo", 200)), &created) != nil || len(created) != 1 {
		t.Fatal("MCP shortcut missing from REST directory")
	}
	call("update_shortcut", `{"editVersion":1,"id":"`+created[0].ID+`","provider":"go","name":"Argo CD","url":"https://new.local","keyword":"argo","personal":true}`)
	stale, err := json.Marshal(created[0])
	if err != nil {
		t.Fatal(err)
	}
	request("PUT", "/api/shortcuts/"+created[0].ID, string(stale), 409)
	if !strings.Contains(get("/api/shortcuts?q=argo", 200), "generic-cloud") || !strings.Contains(call("list_shortcuts", "{}"), "new.local") || get("/s/go?q=argo", 302) != "https://new.local" {
		t.Fatal("MCP edit was not applied")
	}
	call("update_shortcut", `{"id":"`+created[0].ID+`","provider":"go","name":"Argo CD","url":"https://new.local","keyword":"argo","personal":true,"icon":""}`)
	if strings.Contains(call("list_shortcuts", "{}"), "generic-cloud") {
		t.Fatal("MCP did not clear icon")
	}
	const video = `"key":"yt","name":"YouTube","template":"https://video.example/results?search_query={q}","enabled":true}`
	call("save_provider", `{"icon":"generic-video",`+video)
	if !strings.Contains(call("list_providers", "{}"), "YouTube") {
		t.Fatal("provider")
	}
	var providers []catalog.Provider
	if json.Unmarshal([]byte(get("/api/providers", 200)), &providers) != nil {
		t.Fatal("invalid provider list")
	}
	for _, p := range providers {
		if p.Key == "yt" {
			call("save_provider", `{"id":"`+p.ID+`",`+video)
			if !strings.Contains(request("PUT", "/api/providers/"+p.ID, "{"+video, 200), "generic-video") {
				t.Fatal("MCP or REST cleared omitted provider icon")
			}
			request("PUT", "/api/providers/"+p.ID, `{"editVersion":1,`+video, 409)
			rejected := request("POST", "/mcp", `{"jsonrpc":"2.0","id":3,"method":"tools/call","params":{"name":"save_provider","arguments":{"editVersion":1,"id":"`+p.ID+`",`+video+`}}`, 200)
			if !strings.Contains(rejected, `"isError":true`) || !strings.Contains(rejected, "entry changed") {
				t.Fatal(rejected)
			}
			request("PUT", "/api/providers/"+p.ID, `{"icon":"",`+video, 200)
			if strings.Contains(call("list_providers", "{}"), "generic-video") {
				t.Fatal("provider reset did not reach MCP")
			}
			call("delete_provider", `{"id":"`+p.ID+`"}`)
		}
	}
	if strings.Contains(call("list_providers", "{}"), "YouTube") {
		t.Fatal("MCP delete was not applied")
	}
	// The first update in the batch must roll back if the shortcut update fails.
	store.WaitForVisits()
	counts := func() (int, int) {
		t.Helper()
		var provider, shortcut int
		if err := db.Read.QueryRow("SELECT p.uses,s.uses FROM providers p JOIN shortcuts s ON s.provider=p.key WHERE s.keyword='nas'").Scan(&provider, &shortcut); err != nil {
			t.Fatal(err)
		}
		return provider, shortcut
	}
	pBefore, sBefore := counts()
	fault := `CREATE TRIGGER block_count BEFORE UPDATE OF uses ON shortcuts BEGIN SELECT RAISE(ABORT,'private_error'); END`
	if dsn != "" {
		fault = `ALTER TABLE shortcuts ADD CONSTRAINT private_error CHECK (uses<0) NOT VALID`
	}
	if _, err := db.Write.Exec(fault); err != nil {
		t.Fatal(err)
	}
	readMetrics := func() report {
		t.Helper()
		data := get("/api/metrics", 200)
		for _, secret := range []string{token, "reader", "private", "storage", "local", "files", "https", "http://", "ws_"} {
			if strings.Contains(data, secret) {
				t.Fatal("sensitive data in metrics")
			}
		}
		var m report
		if err := json.Unmarshal([]byte(data), &m); err != nil {
			t.Fatal(err)
		}
		for _, totals := range []lookups{m.Navigation, m.Preview} {
			var sum uint64
			for _, n := range totals.Latency {
				sum += n
			}
			if sum != totals.Errors+totals.Hits+totals.Misses || len(m.BoundsMS) != len(totals.Latency)-1 {
				t.Fatal("incorrect latency histogram")
			}
		}
		return m
	}
	before := readMetrics()
	if before.CounterFailures != 0 {
		t.Fatalf("lost %d visits before fault injection", before.CounterFailures)
	}
	var log bytes.Buffer
	defer slog.SetDefault(slog.Default())
	slog.SetDefault(slog.New(slog.NewTextHandler(&log, nil)))
	if !strings.Contains(get("/api/resolve?provider=go&q=files", 200), "storage.local") {
		t.Fatal("preview failed")
	}
	call("resolve_shortcut", `{"provider":"go","query":"files"}`)
	store.WaitForVisits()
	if store.VisitFailures() != 0 {
		t.Fatal("preview attempted a write")
	}
	for range 2 {
		if get("/s/go?q=files+private_search", 302) != "http://storage.local" {
			t.Fatal("failed counter suppressed redirect")
		}
		store.WaitForVisits()
	}
	if p, s := counts(); p != pBefore || s != sBefore || store.VisitFailures() != 2 {
		t.Fatal("non-atomic or unreported counter failure")
	}
	if strings.Count(log.String(), "Visit counts lost") != 1 || strings.Contains(log.String(), "private_") || strings.Contains(log.String(), "storage.local") || strings.Contains(log.String(), "files") {
		t.Fatal("expected one redacted warning")
	}
	get("/s/go?q=no-such-keyword", 200)
	get("/api/resolve?provider=unknown&q=anything", 200)
	if _, err := db.Write.Exec("ALTER TABLE keywords RENAME TO offline_keywords"); err != nil {
		t.Fatal(err)
	}
	get("/s/go?q=files", 500)
	get("/api/resolve?provider=go&q=files", 500)
	after := readMetrics()
	if after.CounterFailures != 2 || after.Database.Limit != db.Stats().MaxOpenConnections ||
		after.Navigation.Hits != before.Navigation.Hits+2 || after.Navigation.Errors != before.Navigation.Errors+1 ||
		after.Preview.Hits != before.Preview.Hits+2 || after.Preview.Errors != before.Preview.Errors+1 ||
		after.Navigation.Misses != before.Navigation.Misses+1 || after.Preview.Misses != before.Preview.Misses+1 {
		t.Fatalf("metrics mismatch: %+v -> %+v", before, after)
	}
}

func TestOperationalAccess(t *testing.T) {
	db, err := catalog.Open(t.Context(), t.TempDir(), "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	clearAuthConfig(t)
	a, err := auth.New(t.Context(), db.Read, db.Write, "")
	if err != nil {
		t.Fatal(err)
	}
	app := func(cfg Config) http.Handler {
		h, err := New(a, catalog.NewStore(db), fstest.MapFS{"index.html": {}}, &discovery.Service{}, cfg)
		if err != nil {
			t.Fatal(err)
		}
		return h
	}
	check := func(h http.Handler, method, path, body string, want int) {
		t.Helper()
		req := httptest.NewRequest(method, "http://localhost"+path, strings.NewReader(body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, req)
		if rec.Code != want {
			t.Fatalf("%s: status %d, want %d", path, rec.Code, want)
		}
	}
	check(app(Config{}), "GET", "/api/metrics", "", 404)
	h := app(Config{Metrics: true})
	check(h, "POST", "/api/setup", `{"open":true}`, 204)
	check(h, "GET", "/api/metrics", "", 403)
	check(h, "GET", "/api/diagnostics", "", 403)
	s := server{store: catalog.NewStore(db)}
	const secret = "private.example.org"
	sources := []discovery.Status{
		{Source: "docker", State: "error", LastSync: time.Unix(1, 0),
			DiscoveryReport: catalog.DiscoveryReport{Skipped: 1, Details: []catalog.SkippedEntry{{Identifier: secret, Reason: "Invalid keyword"}}}},
		{Source: "kubernetes", State: secret},
		{Source: secret},
	}
	session := auth.Session{OIDC: true, OIDCRedirectURI: secret, User: &auth.User{ID: secret, Username: secret}}
	text := s.diagnostics(t.Context(), Config{BaseURL: secret, Version: secret}, session, sources)
	if strings.Contains(text, secret) || !strings.Contains(text, "Waystone dev") || !strings.Contains(text, "OpenID Connect true") || !strings.Contains(text, "docker discovery error, last success 1970-01-01T00:00:01Z") || !strings.Contains(text, "kubernetes discovery unknown, last success none since startup") {
		t.Fatal("unsafe or incomplete diagnostics")
	}
	if err := db.Close(); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(s.diagnostics(t.Context(), Config{Version: "0.2.2"}, session, nil), "Waystone 0.2.2\nDatabase SQLite (unavailable)") {
		t.Fatal("missing release version or readiness failure")
	}
}

func TestTransferAdmission(t *testing.T) {
	s := server{
		uploads: make(chan struct{}, 2), uploaders: new(sync.Map),
		imports: make(chan struct{}, 1), exports: make(chan struct{}, 1), exporters: new(sync.Map),
	}
	s.exports <- struct{}{}
	rec := httptest.NewRecorder()
	s.export(rec, httptest.NewRequest("GET", "/api/export?parts=true", nil), auth.User{})
	if rec.Code != 429 || rec.Header().Get("Retry-After") == "" {
		t.Fatal("too many exports could hold every database reader")
	}
	try := func(body string) *httptest.ResponseRecorder {
		r := httptest.NewRequest("POST", "/api/import", strings.NewReader(body))
		r.ContentLength = -1
		r.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		headers(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			s.importData(w, r, auth.User{ID: "member"})
		})).ServeHTTP(rec, r)
		return rec
	}
	s.uploaders.Store("member", struct{}{})
	if res := try("{}"); res.Code != 429 {
		t.Fatal("expected one upload per account")
	}
	s.uploaders.Delete("member")
	s.uploads <- struct{}{}
	if res := try("{}"); res.Code != 400 {
		t.Fatal("a different account should be able to submit a file")
	}
	s.uploads <- struct{}{}
	if res := try("{}"); res.Code != 429 {
		t.Fatal("expected bounded uploads")
	}
	<-s.uploads
	<-s.uploads
	s.imports <- struct{}{}
	if res := try("{"); res.Code != 400 {
		t.Fatal("check the request body before reserving the catalog")
	}
	if res := try("{}"); res.Code != 429 || res.Header().Get("Retry-After") == "" {
		t.Fatal("expected busy response")
	}
	<-s.imports
	if res := try(`{"data":"` + strings.Repeat(" ", catalog.MaxImportBytes) + `"}`); res.Code != 413 {
		t.Fatal("streamed import exceeded limit")
	}
	if res := try("{}"); res.Code != 400 || len(s.imports) != 0 || len(s.uploads) != 0 {
		t.Fatal("failed import held the import slot")
	}
}

func TestHostNames(t *testing.T) {
	hosts, err := allowedHosts("https://go.example.com:8443", "lab.example, waystone")
	if err != nil {
		t.Fatal(err)
	}
	h := hosts.check(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { w.WriteHeader(204) }))
	for host, want := range map[string]int{
		"localhost:8080": 204, "127.0.0.1": 204, "192.0.2.3:8080": 204,
		"[::1]:8080": 204, "[2001:db8::5]": 204, "GO.EXAMPLE.COM.:8443": 204,
		"lab.example": 204, "waystone:8080": 204, "other.example": 421,
		"sub.lab.example": 421, "localhost.example": 421, "": 421,
	} {
		r := httptest.NewRequest("GET", "/", nil)
		r.Host = host
		r.Header.Set("X-Forwarded-Host", "go.example.com")
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != want {
			t.Errorf("host %q returned %d, want %d", host, rec.Code, want)
		}
	}
	for _, base := range []string{"ftp://example.org", "https://example.org/path", "https://name@example.org", "https://example.org:65536", "example.org", "https://example.org?foo"} {
		if _, err := allowedHosts(base, ""); err == nil {
			t.Errorf("accepted base URL %q", base)
		}
	}
	for _, value := range []string{"*.example.com", "a,,b", "https://go.example.com", "a b", "example.com:443", "a..b"} {
		if _, err := allowedHosts("", value); err == nil {
			t.Errorf("accepted alias %q", value)
		}
	}
}

func TestServer(t *testing.T) {
	t.Run("SQLite", func(t *testing.T) { exercise(t, "") })
	t.Run("PostgreSQL", func(t *testing.T) { exercise(t, testdb.Postgres(t)) })
}

func TestCrossOrigin(t *testing.T) {
	h := headers(http.NewCrossOriginProtection().Handler(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) { t.Error("unexpected write") })))
	for _, media := range []string{"text/plain", "application/json"} {
		r := httptest.NewRequest("POST", "https://waystone.local/api/setup", nil)
		r.Header.Set("Origin", "https://other.example")
		r.Header.Set("Content-Type", media)
		rec := httptest.NewRecorder()
		h.ServeHTTP(rec, r)
		if rec.Code != 415 && rec.Code != 403 {
			t.Fatal(rec.Code)
		}
	}
}

// stalled is a download that nobody reads.
type stalled struct {
	*httptest.ResponseRecorder
	started, release chan struct{}
}

func (w stalled) Write(b []byte) (int, error) {
	select {
	case <-w.started:
	default:
		close(w.started)
	}
	<-w.release
	return len(b), nil
}

func TestSlowExportBlocksOnlyItsAccount(t *testing.T) {
	dsn := testdb.Postgres(t)
	db, err := catalog.Open(t.Context(), t.TempDir(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	s := server{store: catalog.NewStore(db), exports: make(chan struct{}, 2), exporters: new(sync.Map)}
	export := func(w http.ResponseWriter, user string) {
		s.export(w, httptest.NewRequest("GET", "/api/export", nil), auth.User{ID: user, Admin: true})
	}
	slow := stalled{httptest.NewRecorder(), make(chan struct{}), make(chan struct{})}
	var wg sync.WaitGroup
	wg.Go(func() { export(slow, "slow") })
	<-slow.started
	for user, want := range map[string]int{"slow": 429, "other": 200} {
		rec := httptest.NewRecorder()
		if export(rec, user); rec.Code != want {
			t.Errorf("%s got %d, want %d", user, rec.Code, want)
		}
	}
	close(slow.release)
	wg.Wait()
	rec := httptest.NewRecorder()
	if export(rec, "slow"); rec.Code != 200 {
		t.Fatal("a finished export still blocks its account")
	}
}
