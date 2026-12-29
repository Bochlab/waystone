package auth

import (
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"net/url"
	"sync"
	"testing"
	"time"

	"github.com/coreos/go-oidc/v3/oidc"
	"github.com/coreos/go-oidc/v3/oidc/oidctest"
	"golang.org/x/oauth2"
)

func TestOIDC(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	key, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	provider := &oidctest.Server{
		PublicKeys: []oidctest.PublicKey{{PublicKey: key.Public(), KeyID: "mock", Algorithm: oidc.ES256}},
		Algorithms: []string{oidc.ES256},
	}
	var requests sync.Map
	mux := http.NewServeMux()
	mux.Handle("/", provider)
	mux.HandleFunc("POST /token", func(w http.ResponseWriter, r *http.Request) {
		id, secret, ok := r.BasicAuth()
		code := r.FormValue("code")
		request, found := requests.LoadAndDelete(code)
		if !ok || id != "client" || secret != url.QueryEscape("test secret") || !found ||
			r.FormValue("redirect_uri") != "https://go.example.com/auth/callback" {
			t.Error("unexpected exchange request")
			w.WriteHeader(400)
			return
		}
		q := request.(url.Values)
		if oauth2.S256ChallengeFromVerifier(r.FormValue("code_verifier")) != q.Get("code_challenge") {
			t.Error("PKCE challenge mismatch")
			w.WriteHeader(400)
			return
		}
		claims := map[string]any{
			"iss": "http://" + r.Host, "aud": id, "sub": "subject-1", "nonce": q.Get("nonce"),
			"preferred_username": "Owner", "exp": time.Now().Add(time.Minute).Unix(), "iat": time.Now().Unix(),
		}
		switch code {
		case "bad-nonce":
			claims["nonce"] = "invalid"
		case "bad-aud":
			claims["aud"] = "elsewhere"
		case "bad-azp":
			claims["azp"] = "another-client"
		case "expired":
			claims["exp"] = time.Now().Add(-time.Minute).Unix()
		case "promoted", "kept":
			claims["groups"] = []string{"people", "waystone admins"}
		case "one-group":
			claims["groups"] = "waystone admins"
		case "similar":
			claims["groups"] = []string{"Waystone Admins", "waystone admins 2"}
		case "odd":
			claims["groups"] = map[string]any{"waystone admins": true}
		case "rename":
			claims["preferred_username"] = "new-name"
		}
		raw, _ := json.Marshal(claims)
		token := oidctest.SignIDToken(key, "mock", oidc.ES256, string(raw))
		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(map[string]string{"access_token": "test", "token_type": "Bearer", "id_token": token})
	})
	server := httptest.NewServer(mux)
	defer server.Close()
	provider.SetIssuer(server.URL)
	t.Setenv("WAYSTONE_OIDC_ISSUER", server.URL)
	t.Setenv("WAYSTONE_OIDC_CLIENT_ID", "client")
	t.Setenv("WAYSTONE_OIDC_CLIENT_SECRET", "test secret")
	owner := newBrowser(t, db)
	if owner.session().OIDC {
		t.Fatal("SSO available before local setup")
	}
	owner.call("POST", "/api/setup", ownerLogin, 204)
	if owner.session().OIDCRedirectURI != "https://go.example.com/auth/callback" {
		t.Fatal("administrator does not see the configured callback URI")
	}
	b := owner.fresh()
	if s := b.session(); !s.OIDC || s.OIDCRedirectURI != "" {
		t.Fatal("sign-in should offer SSO without administrator settings")
	}
	const path = "/s/go?q=repo+waystone"
	alias := b.call("GET", "https://links.example.com/auth/oidc?next="+url.QueryEscape(path)+"&extra=drop", "", 302)
	location, err := alias.Result().Location()
	if err != nil || location.Scheme != "https" || location.Host != "go.example.com" ||
		location.Path != "/auth/oidc" || location.Query().Get("next") != path || location.Query().Has("extra") ||
		len(alias.Result().Cookies()) != 0 {
		t.Fatal("expected a redirect to the public host before setting cookies")
	}
	b.call("GET", "https://links.example.com"+location.RequestURI(), "", 303)
	begin := func(target, code string) string {
		t.Helper()
		res := b.call("GET", target, "", 302)
		redirect, err := url.Parse(res.Header().Get("Location"))
		if err != nil {
			t.Fatal(err)
		}
		q := redirect.Query()
		if redirect.Scheme+"://"+redirect.Host+redirect.Path != server.URL+"/auth" ||
			q.Get("state") == "" || q.Get("nonce") == "" || q.Get("code_challenge_method") != "S256" ||
			q.Get("response_type") != "code" || q.Get("client_id") != "client" {
			t.Fatalf("bad authorization request: %s", redirect)
		}
		requests.Store(code, q)
		return "/auth/callback?code=" + code + "&state=" + q.Get("state")
	}
	start := func(next, code string) string {
		// The reverse proxy terminates TLS and may include the default port.
		return begin("http://GO.EXAMPLE.COM:443/auth/oidc?next="+url.QueryEscape(next), code)
	}
	check := func(callback, want string) {
		t.Helper()
		res := b.call("GET", callback, "", 303)
		if got := res.Header().Get("Location"); got != want {
			t.Fatalf("redirect to %q, want %q", got, want)
		}
	}
	check(start("/", "state")+"-invalid", "/?error=oidc")
	for _, invalid := range []string{"bad-nonce", "bad-aud", "bad-azp", "expired"} {
		check(start("/", invalid), "/?error=oidc")
		if b.session().User != nil {
			t.Fatal("invalid ID token accepted")
		}
	}
	cb := begin(location.String(), "ok")
	flow := b.cookies["__Host-waystone_oidc"]
	check(cb, path)
	user := b.session().User
	if user == nil || user.Local || user.Admin || user.Owner || user.ID == owner.session().User.ID || user.Username != "Owner" {
		t.Fatalf("SSO user was not isolated from local owner: %+v", user)
	}
	b.call("PUT", "/api/password", "{}", 403)
	b.call("POST", "/api/logout", "{}", 204)
	b.cookies[flow.Name] = flow
	check(cb, "/?error=oidc")
	if b.session().User != nil {
		t.Fatal("OIDC flow accepted twice")
	}
	check(start("//other.example/s/go", "rename"), "/")
	if u := b.session().User; u.ID != user.ID || u.Username != "new-name" {
		t.Fatal("OIDC subject changed on rename")
	}
	check(start("/", "promoted"), "/")
	if b.session().User.Admin {
		t.Fatal("a group gave administrator access without the setting")
	}
	b.service.oidc.admins = "waystone admins"
	b.call("GET", "/api/users", "", 403)
	for _, step := range []struct {
		code  string
		admin bool
	}{{"promoted", true}, {"kept", true}, {"similar", false}, {"one-group", true}, {"odd", false}, {"promoted", true}} {
		check(start("/", step.code), "/")
		if u := b.session().User; u == nil || u.ID != user.ID || u.Admin != step.admin || u.Local || u.Owner {
			t.Fatalf("%s: unexpected account %+v", step.code, u)
		}
	}
	b.call("GET", "/api/users", "", 200)
	b.call("DELETE", "/api/users/"+owner.session().User.ID, "", 404)
	agent := b.fresh()
	agent.bearer = decode[map[string]string](t, b.call("POST", "/api/tokens", `{"name":"SSO"}`, 201))["token"]
	if !agent.session().User.Admin {
		t.Fatal("token did not inherit administrator rights")
	}
	var until int64
	if err := db.QueryRow("SELECT oidc_admin_until FROM users WHERE id=$1", user.ID).Scan(&until); err != nil ||
		until <= time.Now().Unix() || until > time.Now().Add(maxLifetime).Unix() {
		t.Fatal("invalid administrator deadline", until, err)
	}
	// The token is new, but the provider's last confirmation has expired.
	if _, err := db.Exec("UPDATE users SET oidc_admin_until=$1 WHERE id=$2", time.Now().Unix(), user.ID); err != nil {
		t.Fatal(err)
	}
	b.call("GET", "/api/users", "", 403)
	if u := agent.session().User; u == nil || u.Admin || u.ID != user.ID {
		t.Fatal("expired group membership should leave ordinary token access")
	}
	for _, u := range decode[[]User](t, owner.call("GET", "/api/users", "", 200)) {
		if u.ID == user.ID && u.Admin {
			t.Fatal("expired role in account list")
		}
	}
	check(start("/", "kept"), "/")
	b.call("POST", "/api/logout", "{}", 204)
	if !agent.session().User.Admin {
		t.Fatal("a confirmed role should survive browser sign-out")
	}
	check(start("/", "similar"), "/")
	if agent.session().User.Admin {
		t.Fatal("token kept administrator rights after leaving the group")
	}
	check(start("/", "promoted"), "/")
	if _, err := New(t.Context(), db, db, "https://go.example.com"); err != nil {
		t.Fatal(err)
	}
	if u := b.session().User; u == nil || u.Admin || !owner.session().User.Admin {
		t.Fatal("removing the setting should end only the role that single sign-on gave")
	}
	b.service.oidc.admins = ""
	pathToUser := "/api/users/" + user.ID + "/suspension"
	owner.call("PUT", pathToUser, `{"suspended":true}`, 204)
	agent.call("GET", "/api/session", "", 401)
	if b.session().User != nil {
		t.Fatal("suspended SSO session retained access")
	}
	check(start("/", "denied"), "/?error=oidc")
	owner.call("PUT", pathToUser, `{"suspended":false}`, 204)
	agent.call("GET", "/api/session", "", 401)
	if b.session().User != nil {
		t.Fatal("reactivation restored an old session")
	}
	check(start("/", "restored"), "/")
	if u := b.session().User; u == nil || u.ID != user.ID {
		t.Fatal("reactivation lost SSO identity")
	}
	token := decode[map[string]string](t, b.call("POST", "/api/tokens", `{"name":"new"}`, 201))["token"]
	b.service.oidc.starts = newThrottle(0, 1)
	b.service.oidc.starts.allow("192.0.2.2", time.Time{})
	limited := b.fresh()
	limited.remoteAddr = "192.0.2.2:1234"
	limited.call("GET", "https://go.example.com/auth/oidc", "", 303)
	b.call("GET", "https://go.example.com/auth/oidc", "", 302)

	cleanEnv(t)
	local := newBrowser(t, db)
	local.cookies = b.cookies
	if local.session().User != nil {
		t.Fatal("disabled issuer still authenticated an SSO session")
	}
	local.bearer = token
	local.call("GET", "/api/session", "", 401)
}

func TestOIDCConfig(t *testing.T) {
	cleanEnv(t)
	db := testDB(t)
	t.Setenv("WAYSTONE_OIDC_ISSUER", "https://issuer.example/")
	if _, err := New(t.Context(), db, db, "https://go.example.com"); err == nil {
		t.Fatal("accepted partial configuration")
	}
	t.Setenv("WAYSTONE_OIDC_CLIENT_ID", "example")
	t.Setenv("WAYSTONE_OIDC_CLIENT_SECRET", "example")
	if _, err := New(t.Context(), db, db, "http://go.example.com"); err == nil {
		t.Fatal("allowed remote HTTP callback")
	}
	t.Setenv("WAYSTONE_OIDC_ISSUER", "http://issuer.example/")
	if _, err := New(t.Context(), db, db, "https://go.example.com"); err == nil {
		t.Fatal("allowed remote HTTP issuer")
	}
}
