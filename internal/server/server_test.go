package server

import (
	"encoding/json"
	"io"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/testdb"
)

func exercise(t *testing.T, dsn string) {
	t.Helper()
	for _, k := range []string{"WAYSTONE_OIDC_ISSUER", "WAYSTONE_OIDC_CLIENT_ID", "WAYSTONE_OIDC_CLIENT_SECRET", "WAYSTONE_SETUP_KEY"} {
		t.Setenv(k, "")
	}
	db, err := catalog.Open(t.Context(), t.TempDir(), dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	a, err := auth.New(t.Context(), db, "")
	if err != nil {
		t.Fatal(err)
	}
	handler, err := New(a, catalog.Store{DB: db}, fstest.MapFS{"index.html": {Data: []byte("Waystone UI")}}, "test", true, &discovery.Service{})
	if err != nil {
		t.Fatal(err)
	}
	ts := httptest.NewServer(handler)
	defer ts.Close()
	client := ts.Client()
	client.CheckRedirect = func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse }
	client.Jar, _ = cookiejar.New(nil)
	token := ""
	request := func(method, path, body string, status int) string {
		t.Helper()
		r, err := http.NewRequest(method, ts.URL+path, strings.NewReader(body))
		if err != nil {
			t.Fatal(err)
		}
		r.Header.Set("Accept", "application/json, text/event-stream")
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
			return res.Header.Get("Location")
		}
		return string(data)
	}
	get := func(path string, status int) string { t.Helper(); return request("GET", path, "", status) }
	get("/readyz", 200)
	get("/api/discovery", 401)
	get("/api/shortcuts", 401)
	if !strings.HasPrefix(get("/s/go?q=nas", 302), "/?next=") {
		t.Fatal("missing login return")
	}
	request("POST", "/api/setup", "null", 400)
	request("POST", "/api/setup", "{} {}", 400)
	request("POST", "/api/setup", `{"username":"`+strings.Repeat("a", 128<<10)+`"}`, 413)
	request("POST", "/api/setup", `{"username":"admin","password":"local-test-pass","anonymous":true}`, 204)
	if strings.TrimSpace(get("/api/discovery", 200)) != "[]" {
		t.Fatal("disabled discovery should return an empty list")
	}
	request("POST", "/api/shortcuts", `{"name":"NAS","keyword":"nas","url":"http://storage.local","aliases":["files"]}`, 200)
	request("POST", "/api/shortcuts", `{"name":"Lab","keyword":"lab","url":"http://lab.local","personal":true}`, 200)
	request("POST", "/api/shortcuts", `{"name":"Bad","keyword":"bad","url":"javascript:alert(1)"}`, 400)
	request("POST", "/api/providers", `{"name":"GitHub","key":"git","template":"https://git.example/search?q={q}"}`, 200)
	if get("/s/go?q=files", 302) != "http://storage.local" || get("/s/git?q=a+%26+b", 302) != "https://git.example/search?q=a%20%26%20b" {
		t.Fatal("redirect")
	}
	if !strings.Contains(get("/api/resolve?provider=go&q=na", 200), "storage.local") {
		t.Fatal("suggestion")
	}
	if !strings.Contains(get("/api/export?format=yaml", 200), "storage.local") {
		t.Fatal("export")
	}
	const member = `{"username":"reader","password":"local-member-pass"}`
	request("POST", "/api/users", member, 201)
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
	if strings.Contains(get("/api/resolve?provider=go&q=na", 200), "storage.local") {
		t.Fatal("anonymous suggestions")
	}
	request("POST", "/api/login", member, 204)
	get("/api/discovery", 403)
	request("POST", "/api/logout", "{}", 204)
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
		return rpc("tools/call", `{"name":"`+name+`","arguments":`+args+`}`)
	}
	call("create_shortcut", `{"provider":"go","name":"Argo CD","url":"https://argo.local","keyword":"argo","personal":true}`)
	if !strings.Contains(call("search_shortcuts", `{"query":"argo"}`), "argo.local") {
		t.Fatal("search")
	}
	if !strings.Contains(call("resolve_shortcut", `{"provider":"go","query":"argo"}`), "argo.local") {
		t.Fatal("resolution")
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
	call("update_shortcut", `{"id":"`+created[0].ID+`","provider":"go","name":"Argo CD","url":"https://new.local","keyword":"argo","personal":true}`)
	if !strings.Contains(call("list_shortcuts", "{}"), "new.local") || get("/s/go?q=argo", 302) != "https://new.local" {
		t.Fatal("MCP edit was not applied")
	}
	call("save_provider", `{"key":"yt","name":"YouTube","template":"https://video.example/results?search_query={q}","enabled":true}`)
	if !strings.Contains(call("list_providers", "{}"), "YouTube") {
		t.Fatal("provider")
	}
	var providers []catalog.Provider
	if json.Unmarshal([]byte(get("/api/providers", 200)), &providers) != nil {
		t.Fatal("invalid provider list")
	}
	for _, p := range providers {
		if p.Key == "yt" {
			call("delete_provider", `{"id":"`+p.ID+`"}`)
		}
	}
	if strings.Contains(call("list_providers", "{}"), "YouTube") {
		t.Fatal("MCP delete was not applied")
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
