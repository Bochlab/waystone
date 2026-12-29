package auth

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"errors"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"regexp"
	"slices"
	"strings"
	"sync"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/coreos/go-oidc/v3/oidc"
	"golang.org/x/oauth2"
)

// Older installations only recorded sign-in deadlines on sessions. Preserve
// the latest one without granting a fresh month to a dormant account.
var OIDCAdminMigration = []string{
	`ALTER TABLE users ADD COLUMN oidc_admin_until BIGINT NOT NULL DEFAULT 0`,
	`UPDATE users SET oidc_admin_until=COALESCE(
		(SELECT MAX(ends) FROM sessions WHERE user_id=users.id), 0)
		WHERE issuer IS NOT NULL AND admin`,
}

type oidcConfig struct {
	issuer   string
	admins   string // members of this group are administrators
	client   oauth2.Config
	starts   *throttle
	mu       sync.Mutex
	verifier *oidc.IDTokenVerifier
}

// Allow cleartext only for a local test provider or loopback development.
func secureURL(raw string) bool {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || u.User != nil || u.Fragment != "" {
		return false
	}
	if u.Scheme == "https" {
		return true
	}
	host := u.Hostname()
	return u.Scheme == "http" && (host == "localhost" || net.ParseIP(host).IsLoopback())
}

func (o *oidcConfig) configure(baseURL string) error {
	if baseURL != "" {
		o.client.RedirectURL = strings.TrimSuffix(baseURL, "/") + "/auth/callback"
	}
	o.issuer = os.Getenv("WAYSTONE_OIDC_ISSUER")
	id, secret := os.Getenv("WAYSTONE_OIDC_CLIENT_ID"), os.Getenv("WAYSTONE_OIDC_CLIENT_SECRET")
	if o.issuer == "" && id == "" && secret == "" {
		return nil
	}
	if id == "" || secret == "" || o.issuer == "" || baseURL == "" {
		return errors.New("OIDC requires WAYSTONE_BASE_URL, WAYSTONE_OIDC_ISSUER, WAYSTONE_OIDC_CLIENT_ID and WAYSTONE_OIDC_CLIENT_SECRET")
	}
	if !secureURL(baseURL) || !secureURL(o.issuer) || strings.ContainsAny(baseURL+o.issuer, "?#") {
		return errors.New("OIDC requires HTTPS base and issuer URLs without queries or fragments (HTTP allowed on loopback)")
	}
	o.admins = strings.TrimSpace(os.Getenv("WAYSTONE_OIDC_ADMIN_GROUP"))
	o.client.ClientID, o.client.ClientSecret = id, secret
	o.client.Scopes = []string{oidc.ScopeOpenID, oidc.ScopeProfile, oidc.ScopeEmail}
	o.starts = newThrottle(2, 24)
	return nil
}

var oidcHTTP = &http.Client{
	Timeout:       10 * time.Second,
	CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
}

// Discover lazily so an unavailable identity provider cannot block local sign-in.
func (o *oidcConfig) discover(ctx context.Context) error {
	o.mu.Lock()
	defer o.mu.Unlock()
	if o.verifier != nil {
		return nil
	}
	provider, err := oidc.NewProvider(ctx, o.issuer)
	if err != nil {
		return err
	}
	var metadata struct {
		JWKS string `json:"jwks_uri"`
	}
	endpoint := provider.Endpoint()
	if provider.Claims(&metadata) != nil || !secureURL(metadata.JWKS) || !secureURL(endpoint.AuthURL) || !secureURL(endpoint.TokenURL) {
		return errors.New("invalid OIDC metadata")
	}
	o.client.Endpoint = endpoint
	o.verifier = provider.VerifierContext(ctx, &oidc.Config{ClientID: o.client.ClientID})
	return nil
}

var searchPath = regexp.MustCompile(`^/s/[a-z0-9][a-z0-9._-]{0,63}$`)

func nextPath(raw string) string {
	u, err := url.ParseRequestURI(raw)
	if err != nil || u.IsAbs() || !searchPath.MatchString(u.Path) {
		return "/"
	}
	path := u.Path + "?q=" + url.QueryEscape(u.Query().Get("q"))
	// Keep the encoded return location inside the browser's cookie limit.
	if len(path) > 2500 {
		return "/"
	}
	return path
}

func oidcError(w http.ResponseWriter, r *http.Request, stage string) {
	// Provider error bodies may contain credentials.
	slog.Warn("OIDC sign-in failed", "stage", stage)
	http.Redirect(w, r, "/?error=oidc", http.StatusSeeOther)
}

const flowAge = 10 * time.Minute

func (s *Service) startOIDC(w http.ResponseWriter, r *http.Request) {
	ctx := oidc.ClientContext(r.Context(), oidcHTTP)
	session, err := s.Session(r)
	if err != nil || !session.OIDC {
		oidcError(w, r, "configuration")
		return
	}
	// The host-only flow cookie must be set on the callback host. A proxy may
	// terminate TLS, so use the configured scheme to normalize default ports.
	next := nextPath(r.URL.Query().Get("next"))
	public, _ := url.Parse(s.oidc.client.RedirectURL)
	port := ":443"
	if public.Scheme == "http" {
		port = ":80"
	}
	if !strings.EqualFold(strings.TrimSuffix(r.Host, port), strings.TrimSuffix(public.Host, port)) {
		if r.URL.Query().Has("canonical") {
			// Stop if a reverse proxy keeps replacing the public Host header.
			oidcError(w, r, "public host")
			return
		}
		public.Path = "/auth/oidc"
		public.RawQuery = "canonical=1&next=" + url.QueryEscape(next)
		http.Redirect(w, r, public.String(), http.StatusFound)
		return
	}
	if !s.oidc.starts.allow(s.proxies.client(r), time.Now()) {
		oidcError(w, r, "rate limit")
		return
	}
	if s.oidc.discover(ctx) != nil {
		oidcError(w, r, "discovery")
		return
	}
	state, nonce := rand.Text(), rand.Text()
	verifier := oauth2.GenerateVerifier()
	// Only the browser holds the intended search and PKCE verifier.
	flow := nonce + "." + verifier + "." + base64.RawURLEncoding.EncodeToString([]byte(next))
	now := time.Now()
	_, err = s.write.ExecContext(ctx, "DELETE FROM oidc_flows WHERE expires <= $1", now.Unix())
	if err == nil {
		_, err = s.write.ExecContext(ctx, "INSERT INTO oidc_flows(digest,state,expires) VALUES($1,$2,$3)",
			digest(flow), state, now.Add(flowAge).Unix())
	}
	if err != nil {
		oidcError(w, r, "flow storage")
		return
	}
	s.cookie(w, r, "waystone_oidc", flow, int(flowAge.Seconds()))
	target := s.oidc.client.AuthCodeURL(state, oidc.Nonce(nonce), oauth2.S256ChallengeOption(verifier))
	http.Redirect(w, r, target, http.StatusFound)
}

// groups accepts a list or one name. Any other shape means no groups, so that
// a claim meant for another application cannot stop people from signing in.
type groups []string

func (g *groups) UnmarshalJSON(raw []byte) error {
	var name string
	if json.Unmarshal(raw, (*[]string)(g)) == nil {
		return nil
	}
	*g = nil
	if json.Unmarshal(raw, &name) == nil {
		*g = groups{name}
	}
	return nil
}

func (s *Service) callback(w http.ResponseWriter, r *http.Request) {
	ctx := oidc.ClientContext(r.Context(), oidcHTTP)
	c, err := r.Cookie(s.cookieName(r, "waystone_oidc"))
	s.cookie(w, r, "waystone_oidc", "", -1)
	q := r.URL.Query()
	if err != nil || s.oidc.issuer == "" || q.Get("state") == "" || q.Get("code") == "" || q.Has("error") {
		oidcError(w, r, "callback")
		return
	}
	flow := strings.Split(c.Value, ".")
	result, err := s.write.ExecContext(ctx, `DELETE FROM oidc_flows WHERE digest = $1 AND state = $2 AND expires > $3`,
		digest(c.Value), q.Get("state"), time.Now().Unix())
	if err != nil {
		oidcError(w, r, "flow storage")
		return
	}
	if n, err := result.RowsAffected(); n != 1 || err != nil || len(flow) != 3 {
		oidcError(w, r, "state")
		return
	}
	if s.oidc.discover(ctx) != nil {
		oidcError(w, r, "discovery")
		return
	}
	token, err := s.oidc.client.Exchange(ctx, q.Get("code"), oauth2.VerifierOption(flow[1]))
	if err != nil {
		oidcError(w, r, "code exchange")
		return
	}
	raw, _ := token.Extra("id_token").(string)
	idToken, err := s.oidc.verifier.Verify(ctx, raw)
	if err != nil || idToken.Nonce != flow[0] || idToken.Subject == "" || strings.ContainsRune(idToken.Subject, 0) {
		oidcError(w, r, "ID token")
		return
	}
	var claims struct {
		Username        string `json:"preferred_username"`
		Name            string `json:"name"`
		AuthorizedParty string `json:"azp"`
		Groups          groups `json:"groups"`
	}
	if idToken.Claims(&claims) != nil || (claims.AuthorizedParty != "" && claims.AuthorizedParty != s.oidc.client.ClientID) ||
		(len(idToken.Audience) > 1 && claims.AuthorizedParty == "") {
		oidcError(w, r, "claims")
		return
	}
	name := "SSO user"
	for _, value := range []string{claims.Username, claims.Name, idToken.Subject} {
		v := strings.TrimSpace(value)
		if v != "" && utf8.RuneCountInString(v) <= 128 && strings.IndexFunc(v, unicode.IsControl) < 0 {
			name = v
			break
		}
	}
	tx, err := s.write.BeginTx(ctx, nil)
	if err != nil {
		oidcError(w, r, "account storage")
		return
	}
	defer tx.Rollback()
	// Display names and email addresses are never account identifiers.
	freshID := rand.Text()
	var id string
	admin := s.oidc.admins != "" && slices.Contains(claims.Groups, s.oidc.admins)
	var until int64
	if admin {
		until = time.Now().Add(maxLifetime).Unix()
	}
	// The provider decides at every sign-in, so leaving the group also takes the role away.
	err = tx.QueryRowContext(ctx, `UPDATE users SET admin=$1
		WHERE issuer=$2 AND subject=$3 AND admin<>$1 AND NOT suspended RETURNING id`, admin, s.oidc.issuer, idToken.Subject).Scan(&id)
	if err != nil && !errors.Is(err, sql.ErrNoRows) {
		oidcError(w, r, "account storage")
		return
	}
	changed := id != ""
	err = tx.QueryRowContext(ctx, `INSERT INTO users(id,username,admin,issuer,subject,oidc_admin_until)
		VALUES($1,$2,$3,$4,$5,$6) ON CONFLICT (issuer,subject) DO UPDATE SET
		username=excluded.username, admin=excluded.admin, oidc_admin_until=excluded.oidc_admin_until
		WHERE NOT users.suspended RETURNING id`, freshID, name, admin, s.oidc.issuer, idToken.Subject, until).Scan(&id)
	if err != nil || s.signIn(w, r, tx, id) != nil {
		oidcError(w, r, "account storage")
		return
	}
	if id == freshID {
		slog.Info("authentication changed", "action", "user.provision", "actor", id, "admin", admin)
	} else if changed {
		slog.Info("authentication changed", "action", "user.role", "actor", id, "admin", admin)
	}
	next, _ := base64.RawURLEncoding.DecodeString(flow[2])
	http.Redirect(w, r, nextPath(string(next)), http.StatusSeeOther)
}
