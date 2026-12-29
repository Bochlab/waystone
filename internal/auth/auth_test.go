package auth

import (
	"database/sql"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"slices"
	"strings"
	"testing"

	"github.com/bochlab/waystone/internal/testdb"
	"github.com/go-chi/chi/v5"
	_ "modernc.org/sqlite"
)

const ownerLogin = `{"username":"Owner","password":"waystone test pass"}`

type browser struct {
	t          *testing.T
	app        http.Handler
	service    *Service
	remoteAddr string
	cookies    map[string]*http.Cookie
	bearer     string
}

func (b browser) fresh() browser {
	return browser{t: b.t, app: b.app, service: b.service, cookies: map[string]*http.Cookie{}}
}

func (b browser) call(method, path, body string, want int) *httptest.ResponseRecorder {
	b.t.Helper()
	req := httptest.NewRequestWithContext(b.t.Context(), method, path, strings.NewReader(body))
	if b.remoteAddr != "" {
		req.RemoteAddr = b.remoteAddr
	}
	if b.bearer != "" {
		req.Header.Set("Authorization", "Bearer "+b.bearer)
	}
	for _, c := range b.cookies {
		req.AddCookie(c)
	}
	rec := httptest.NewRecorder()
	b.app.ServeHTTP(rec, req)
	if rec.Code != want {
		b.t.Fatalf("%s %s returned %d, want %d: %s", method, path, rec.Code, want, rec.Body.String())
	}
	for _, c := range rec.Result().Cookies() {
		if c.MaxAge < 0 {
			delete(b.cookies, c.Name)
		} else {
			b.cookies[c.Name] = c
		}
	}
	return rec
}

func decode[T any](t *testing.T, res *httptest.ResponseRecorder) T {
	t.Helper()
	var v T
	if err := json.Unmarshal(res.Body.Bytes(), &v); err != nil {
		t.Fatal(err)
	}
	return v
}

func (b browser) session() Session {
	b.t.Helper()
	return decode[Session](b.t, b.call("GET", "/api/session", "", 200))
}

func cleanEnv(t *testing.T) {
	t.Helper()
	for _, k := range []string{"WAYSTONE_TRUSTED_PROXIES", "WAYSTONE_SETUP_KEY", "WAYSTONE_OIDC_ISSUER", "WAYSTONE_OIDC_CLIENT_ID", "WAYSTONE_OIDC_CLIENT_SECRET", "WAYSTONE_OIDC_ADMIN_GROUP"} {
		t.Setenv(k, "")
	}
}

func testDB(t *testing.T) *sql.DB {
	t.Helper()
	driver, dsn := "sqlite", ":memory:?_pragma=foreign_keys(1)"
	if os.Getenv("WAYSTONE_TEST_DATABASE_URL") != "" {
		driver, dsn = "pgx", testdb.Postgres(t)
	}
	db, err := sql.Open(driver, dsn)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { db.Close() })
	if driver == "sqlite" {
		db.SetMaxOpenConns(1)
	}
	for _, q := range slices.Concat(Schema, UsernameMigration, SuspensionMigration, TokenAccessMigration, SessionMigration, OIDCAdminMigration) {
		if _, err := db.Exec(q); err != nil {
			t.Fatal(err)
		}
	}
	return db
}

func newBrowser(t *testing.T, db *sql.DB) browser {
	t.Helper()
	service, err := New(t.Context(), db, db, "https://go.example.com")
	if err != nil {
		t.Fatal(err)
	}
	router := chi.NewRouter()
	service.Routes(router, nil)
	return browser{t: t, app: router, service: service}.fresh()
}

func TestConcurrentSetup(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	b := newBrowser(t, db)
	status := make(chan int, 2)
	for range 2 {
		go func() {
			rec := httptest.NewRecorder()
			b.app.ServeHTTP(rec, httptest.NewRequest("POST", "/api/setup", strings.NewReader(`{"open":true}`)))
			status <- rec.Code
		}()
	}
	first, second := <-status, <-status
	if (first != 204 || second != 409) && (first != 409 || second != 204) {
		t.Fatalf("setup returned %d and %d", first, second)
	}
	if users := decode[[]User](t, b.call("GET", "/api/users", "", 200)); len(users) != 1 || !users[0].Owner {
		t.Fatalf("expected a single owner after setup, got %+v", users)
	}
}

func TestSetupAndPassword(t *testing.T) {
	cleanEnv(t)
	t.Setenv("WAYSTONE_SETUP_KEY", "first visit")
	db := testDB(t)
	owner := newBrowser(t, db)
	if s := owner.session(); !s.SetupRequired || !s.SetupKeyRequired || s.User != nil {
		t.Fatalf("unexpected fresh state: %+v", s)
	}
	owner.call("POST", "/api/setup", ownerLogin, 403)
	owner.call("POST", "/api/setup", `{"setupKey":"first visit","username":"Owner","password":"bad"}`, 400)
	owner.call("POST", "/api/setup", `{"setupKey":"first visit","username":"Owner","password":"waystone test pass"}`, 204)
	owner.call("POST", "/api/setup", `{"setupKey":"first visit","open":true}`, 409)
	cookie := owner.cookies["__Host-waystone"]
	if cookie == nil || !cookie.Secure || !cookie.HttpOnly || cookie.SameSite != http.SameSiteLaxMode ||
		cookie.Domain != "" || cookie.Path != "/" || cookie.MaxAge <= 0 {
		t.Fatalf("unsafe session cookie: %+v", cookie)
	}
	s := owner.session()
	if s.Open || s.Anonymous || s.SetupRequired || s.SetupKeyRequired || s.User == nil || !s.User.Local || !s.User.Admin || !s.User.Owner {
		t.Fatalf("unexpected setup result: %+v", s)
	}
	var hash, stored string
	if err := db.QueryRow("SELECT password_hash, digest FROM users JOIN sessions ON user_id = users.id").Scan(&hash, &stored); err != nil {
		t.Fatal(err)
	}
	if !strings.HasPrefix(hash, "$argon2id$") || stored != digest(cookie.Value) {
		t.Fatal("password or session is not hashed")
	}
	second := owner.fresh()
	second.call("GET", "/api/users", "", 401)
	second.call("POST", "/api/login", `{"username":"unknown","password":"waystone test pass"}`, 401)
	second.call("POST", "/api/login", `{"username":"Owner","password":"bad"}`, 401)
	second.call("POST", "/api/login", `{"username":"owner","password":"waystone test pass"}`, 204)
	owner.call("PUT", "/api/password", `{"currentPassword":"bad","password":"updated password"}`, 403)
	owner.call("PUT", "/api/password", `{"currentPassword":"waystone test pass","password":"updated password"}`, 204)
	if second.session().User != nil || owner.session().User == nil || owner.cookies[cookie.Name].Value == cookie.Value {
		t.Fatal("password update did not rotate and revoke sessions")
	}
	second.call("POST", "/api/login", ownerLogin, 401)
	second.call("POST", "/api/login", `{"username":"Owner","password":"updated password"}`, 204)
	second.call("POST", "/api/logout", "{}", 204)
	if second.session().User != nil || second.cookies["__Host-waystone"] != nil {
		t.Fatal("logout did not clear session")
	}
	if _, err := db.Exec("UPDATE sessions SET expires = 0"); err != nil {
		t.Fatal(err)
	}
	if owner.session().User != nil {
		t.Fatal("expired session accepted")
	}
}

func TestLocalUsernameCase(t *testing.T) {
	cleanEnv(t)
	b := newBrowser(t, testDB(t))
	const upper = `{"username":"INDIGO","password":"waystone test pass"}`
	const lower = `{"username":"indigo","password":"waystone test pass"}`
	b.call("POST", "/api/setup", upper, 204)
	owner := b.session().User
	for _, credentials := range []string{upper, lower} {
		b.call("POST", "/api/logout", "{}", 204)
		b.call("POST", "/api/login", credentials, 204)
		if user := b.session().User; user == nil || user.ID != owner.ID || user.Username != "INDIGO" {
			t.Fatal("case-insensitive login must preserve the original owner and display name")
		}
	}
	b.call("POST", "/api/users", lower, 409)
}

func TestUsersAndTokens(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	owner := newBrowser(t, db)
	owner.call("POST", "/api/setup", ownerLogin, 204)
	owner.call("DELETE", "/api/users/"+owner.session().User.ID, "", 403)
	owner.call("POST", "/api/users", `{"username":"oWnEr","password":"example password"}`, 409)
	owner.call("POST", "/api/users", `{"username":"bad name","password":"example password"}`, 400)
	const user = `{"username":"tester","password":"example password"}`
	u := decode[User](t, owner.call("POST", "/api/users", user, 201))
	if u.Admin || !u.Local || u.Owner {
		t.Fatalf("bad user: %+v", u)
	}
	if users := decode[[]User](t, owner.call("GET", "/api/users", "", 200)); len(users) != 2 {
		t.Fatalf("unexpected users: %+v", users)
	}
	member := owner.fresh()
	member.call("POST", "/api/login", user, 204)
	member.call("GET", "/api/users", "", 403)
	member.call("PUT", "/api/settings", `{"anonymous":true}`, 403)
	member.call("POST", "/api/users", ownerLogin, 403)
	const suspend = `{"suspended":true}`
	const second = `{"username":"second","password":"example password","admin":true}`
	other := decode[User](t, owner.call("POST", "/api/users", second, 201))
	admin := owner.fresh()
	admin.call("POST", "/api/login", `{"username":"second","password":"example password"}`, 204)
	admin.call("PUT", "/api/users/"+owner.session().User.ID+"/suspension", suspend, 404)
	path := "/api/users/" + other.ID + "/suspension"
	admin.call("PUT", path, suspend, 403)
	member.call("PUT", path, suspend, 403)
	owner.call("PUT", path, "{}", 400)
	owner.call("PUT", path, suspend, 204)
	if admin.session().User != nil {
		t.Fatal("suspended administrator retained access")
	}
	member.call("DELETE", "/api/users/"+owner.session().User.ID, "", 403)
	member.call("POST", "/api/tokens", `{"name":"  "}`, 400)
	token := decode[map[string]string](t, member.call("POST", "/api/tokens", `{"name":"MCP"}`, 201))["token"]
	list := member.call("GET", "/api/tokens", "", 200)
	items := decode[[]tokenInfo](t, list)
	if len(items) != 1 || items[0].Name != "MCP" || items[0].ReadOnly || items[0].CreatedAt.IsZero() || strings.Contains(list.Body.String(), token) {
		t.Fatalf("bad token listing: %s", list.Body.String())
	}
	id := items[0].ID
	agent := owner.fresh()
	agent.bearer = token
	if agent.session().User.ID != u.ID {
		t.Fatal("wrong token owner")
	}
	agent.call("POST", "/api/tokens", `{"name":"agent"}`, 403)
	owner.call("DELETE", "/api/tokens/"+id, "", 404)
	member.call("DELETE", "/api/tokens/"+id, "", 204)
	agent.call("GET", "/api/session", "", 401)
	agent.bearer = decode[map[string]string](t, member.call("POST", "/api/tokens", `{"name":"another"}`, 201))["token"]
	owner.call("DELETE", "/api/users/"+u.ID, "", 204)
	agent.call("GET", "/api/session", "", 401)
	if member.session().User != nil {
		t.Fatal("deleted user session still works")
	}
}

func TestSecureOpenInstallation(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	b := newBrowser(t, db)
	b.call("POST", "/api/setup", `{"open":true}`, 204)
	if RecoverOwner(t.Context(), db, "a new example password") == nil {
		t.Fatal("recovered an open instance")
	}
	open := b.fresh().session()
	if !open.Open || open.User == nil || !open.User.Admin || open.User.Local || len(b.cookies) != 0 {
		t.Fatalf("unexpected open state: %+v", open)
	}
	b.call("POST", "/api/users", ownerLogin, 403)
	agent := b.fresh()
	agent.bearer = "ws_invalid"
	agent.call("GET", "/api/session", "", 401)
	agent.bearer = decode[map[string]string](t, b.call("POST", "/api/tokens", `{"name":"open"}`, 201))["token"]
	if agent.session().User.ID != open.User.ID {
		t.Fatal("open token did not authenticate")
	}
	b.call("PUT", "/api/settings", `{"anonymous":true,"username":"owner","password":"secured owner pass"}`, 204)
	if s := b.session(); s.Open || !s.Anonymous || s.User.ID != open.User.ID || !s.User.Local {
		t.Fatalf("bad secured session: %+v", s)
	}
	if s := b.fresh().session(); s.User != nil || !s.Anonymous {
		t.Fatalf("bad signed out session: %+v", s)
	}
	agent.call("GET", "/api/session", "", 401)
	b.call("PUT", "/api/settings", `{"anonymous":false}`, 204)
	b.call("PUT", "/api/settings", `{"anonymous":true,"open":true}`, 400)
	if newBrowser(t, db).session().Anonymous {
		t.Fatal("settings not persisted")
	}
}

func TestRecoverOwner(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	owner := newBrowser(t, db)
	reset := func(password string) error { return RecoverOwner(t.Context(), db, password) }
	const replacement = "new example passphrase"
	if reset(replacement) == nil {
		t.Fatal("recovered an empty instance")
	}
	owner.call("POST", "/api/setup", ownerLogin, 204)
	original := *owner.session().User
	member := owner.fresh()
	const login = `{"username":"regular","password":"regular account test"}`
	owner.call("POST", "/api/users", login, 201)
	member.call("POST", "/api/login", login, 204)
	agent := owner.fresh()
	agent.bearer = decode[map[string]string](t, owner.call("POST", "/api/tokens", `{"name":"integration"}`, 201))["token"]
	if reset("short") == nil || reset(strings.Repeat("a", 1025)) == nil {
		t.Fatal("invalid password accepted")
	}
	if _, err := db.Exec("ALTER TABLE api_tokens RENAME TO offline_tokens"); err != nil {
		t.Fatal(err)
	}
	if reset(replacement) == nil {
		t.Fatal("expected token revocation failure")
	}
	if _, err := db.Exec("ALTER TABLE offline_tokens RENAME TO api_tokens"); err != nil {
		t.Fatal(err)
	}
	if owner.session().User == nil || agent.session().User == nil {
		t.Fatal("failed reset revoked credentials")
	}
	other := owner.fresh()
	other.call("POST", "/api/login", ownerLogin, 204)
	if err := reset(replacement); err != nil {
		t.Fatal(err)
	}
	if owner.session().User != nil || other.session().User != nil || member.session().User == nil {
		t.Fatal("wrong sessions revoked")
	}
	agent.call("GET", "/api/session", "", 401)
	other.call("POST", "/api/login", ownerLogin, 401)
	other.call("POST", "/api/login", `{"username":"Owner","password":"`+replacement+`"}`, 204)
	if *other.session().User != original {
		t.Fatal("owner identity changed")
	}
}
