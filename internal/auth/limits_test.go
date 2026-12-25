package auth

import (
	"bytes"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestClientAddress(t *testing.T) {
	const peer = "192.0.2.1:1234"
	proxies, err := parseProxies("192.0.2.1/32, 2001:db8::/64")
	if err != nil {
		t.Fatal(err)
	}
	if _, err := parseProxies("192.0.2.1/32, broken"); err == nil {
		t.Fatal("accepted malformed proxy configuration")
	}
	for _, tc := range []struct {
		name      string
		trust     trustedProxies
		peer      string
		forwarded []string
		want      string
	}{
		{"disabled", nil, peer, []string{"192.0.2.2"}, "192.0.2.1"},
		{"direct", proxies, "192.0.2.2:4567", []string{"192.0.2.3"}, "192.0.2.2"},
		{"mapped", proxies, "[::ffff:192.0.2.2]:6789", nil, "192.0.2.2"},
		{"IPv6", nil, "[2001:db8:1:2::1]:6789", nil, "2001:db8:1:2::/64"},
		{"IPv6 proxy", proxies, peer, []string{"2001:db8:1:2::abcd"}, "2001:db8:1:2::/64"},
		{"IPv6 fallback", proxies, "[2001:db8::1]:1234", []string{"invalid"}, "2001:db8::/64"},
		{"chain", proxies, peer, []string{"192.0.2.3, 192.0.2.2", "2001:db8::1"}, "192.0.2.2"},
		{"malformed", proxies, peer, []string{"192.0.2.2, invalid, 2001:db8::1"}, "192.0.2.1"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := httptest.NewRequest("GET", "/", nil)
			req.RemoteAddr = tc.peer
			req.Header["X-Forwarded-For"] = tc.forwarded
			if got := tc.trust.client(req); got != tc.want {
				t.Fatalf("client = %q, want %q", got, tc.want)
			}
		})
	}
}

func TestThrottleCapacityAndRefill(t *testing.T) {
	now := time.Unix(1, 0)
	limit := newThrottle(0.5, 1)
	for i := range maxBuckets {
		if !limit.allow(strconv.Itoa(i), now) {
			t.Fatal("new bucket denied")
		}
	}
	if !limit.allow("extra", now) || limit.allow("another", now) || limit.allow("0", now) || len(limit.buckets) != maxBuckets {
		t.Fatal("full map must share a reserve and retain existing limits")
	}
	if limit.allow("0", now.Add(time.Second)) || !limit.allow("0", now.Add(2*time.Second)) {
		t.Fatal("unexpected refill time")
	}
	if !limit.allow("new", now.Add(time.Minute)) || len(limit.buckets) != 1 {
		t.Fatal("replenished buckets were not reclaimed")
	}
}

func TestIndependentAuthLimits(t *testing.T) {
	cleanEnv(t)
	b := newBrowser(t, testDB(t))
	// Spend a client's and a username's allowance with no time-based refill.
	b.service.logins = newThrottle(0, 2)
	b.service.usernames = newThrottle(0, 1)
	for range 2 {
		b.service.logins.allow("192.0.2.1", time.Time{})
	}
	b.service.usernames.allow("member", time.Time{})
	b.call("POST", "/api/setup", ownerLogin, 204)
	rec := b.fresh().call("POST", "/api/login", ownerLogin, 429)
	if rec.Header().Get("Retry-After") == "" {
		t.Fatal("throttled client missing Retry-After")
	}
	b.call("PUT", "/api/settings", `{"anonymous":true}`, 204)

	other := b.fresh()
	other.remoteAddr = "192.0.2.2:1234"
	other.call("POST", "/api/login", `{"username":"mEmBer"}`, 429)

	// A refusal for a single pair must not spend another account-wide token.
	b.service.logins = newThrottle(0, 4)
	b.service.loginPairs = newThrottle(0, 1)
	b.service.usernames = newThrottle(0, 2)
	other.call("POST", "/api/login", ownerLogin, 204)
	other.cookies = map[string]*http.Cookie{} // Forget that this browser is known.
	other.call("POST", "/api/login", strings.ToLower(ownerLogin), 429)
	third := b.fresh()
	third.remoteAddr = "192.0.2.3:1234"
	third.call("POST", "/api/login", ownerLogin, 204)
}

func TestHashCapacity(t *testing.T) {
	cleanEnv(t)
	b := newBrowser(t, testDB(t))
	w := httptest.NewRecorder()
	if !b.service.beginHash(w) || !b.service.beginHash(w) {
		t.Fatal("expected two hash slots")
	}
	b.call("POST", "/api/setup", ownerLogin, 429)
	b.service.endHash()
	b.call("POST", "/api/setup", ownerLogin, 204)
	b.service.endHash()
	if len(b.service.hashes) != 0 {
		t.Fatal("setup did not release its hash slot")
	}
}

func TestAccountEvents(t *testing.T) {
	cleanEnv(t)
	var logs bytes.Buffer
	previous := slog.Default()
	slog.SetDefault(slog.New(slog.NewJSONHandler(&logs, nil)))
	defer slog.SetDefault(previous)
	b := newBrowser(t, testDB(t))
	b.call("POST", "/api/setup", ownerLogin, 204)
	b.call("POST", "/api/login", `{"username":"private-user","password":"private-password"}`, 401)
	b.service.logins = newThrottle(0, 0)
	b.fresh().call("POST", "/api/login", ownerLogin, 429)
	b.fresh().call("POST", "/api/login", ownerLogin, 429)
	if strings.Count(logs.String(), "local sign-in throttled") != 1 {
		t.Fatal("expected one throttling summary")
	}
	token := decode[map[string]string](t, b.call("POST", "/api/tokens", `{"name":"private-label"}`, 201))["token"]
	for _, want := range []string{`"action":"setup"`, `"actor":"` + b.session().User.ID + `"`, `"action":"token.create"`, `"msg":"local sign-in failed"`} {
		if !strings.Contains(logs.String(), want) {
			t.Errorf("missing event field %s", want)
		}
	}
	for _, secret := range []string{"private-", "waystone test pass", "Owner", token, b.cookies["__Host-waystone"].Value, "192.0.2.1"} {
		if strings.Contains(logs.String(), secret) {
			t.Fatal("account log contains private data")
		}
	}
}

func TestKnownBrowserKeepsItsAllowance(t *testing.T) {
	cleanEnv(t)
	b := newBrowser(t, testDB(t))
	b.call("POST", "/api/setup", ownerLogin, 204)
	b.call("PUT", "/api/settings", `{"anonymous":true}`, 204)
	b.call("POST", "/api/users", `{"username":"member","password":"another-long-password"}`, 201)
	b.call("POST", "/api/logout", "{}", 204)
	if b.cookies["__Host-waystone"] != nil || b.cookies["__Host-waystone_known"] == nil {
		t.Fatal("signing out should end the session and keep the browser known")
	}
	// Strangers spent every shared allowance, also from this address.
	exhaust := func() {
		b.service.logins = newThrottle(0, 0)
		b.service.usernames = newThrottle(0, 0)
	}
	exhaust()
	b.fresh().call("POST", "/api/login", ownerLogin, 429)
	b.call("POST", "/api/login", ownerLogin, 204)

	// It gets no extra attempts at another account, and only a few at its own.
	b.call("POST", "/api/login", `{"username":"member","password":"another-long-password"}`, 429)
	b.service.knownLogins = newThrottle(0, 1)
	b.call("POST", "/api/login", `{"username":"owner","password":"wrong"}`, 401)
	b.call("POST", "/api/login", ownerLogin, 429)
	b.service.knownLogins = newThrottle(0, 9)

	// Neither a forged key nor one from before a password change counts.
	old := *b.cookies["__Host-waystone_known"]
	forged := b.fresh()
	id, _, _ := strings.Cut(old.Value, ".")
	forged.cookies["__Host-waystone_known"] = &http.Cookie{Name: "__Host-waystone_known", Value: id + "." + strings.Repeat("0", 64)}
	forged.call("POST", "/api/login", ownerLogin, 429)
	password := decode[credentials](t, &httptest.ResponseRecorder{Body: bytes.NewBufferString(ownerLogin)}).Password
	b.call("PUT", "/api/password", `{"currentPassword":"`+password+`","password":"a-brand-new-password"}`, 204)
	stale := b.fresh()
	stale.cookies["__Host-waystone_known"] = &old
	stale.call("POST", "/api/login", `{"username":"owner","password":"a-brand-new-password"}`, 429)
	b.call("POST", "/api/login", `{"username":"OWNER","password":"a-brand-new-password"}`, 204)
}
