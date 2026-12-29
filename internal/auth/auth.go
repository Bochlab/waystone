// Package auth owns Waystone accounts, browser sessions and API tokens.
package auth

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"database/sql"
	"encoding/hex"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"strings"
	"sync/atomic"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/time/rate"

	"github.com/bochlab/waystone/internal/httpjson"
)

var Schema = []string{
	`CREATE TABLE IF NOT EXISTS users (
		id TEXT PRIMARY KEY, username TEXT NOT NULL, admin BOOLEAN NOT NULL,
		password_hash TEXT, issuer TEXT, subject TEXT, UNIQUE(issuer, subject)
	)`,
	`CREATE UNIQUE INDEX IF NOT EXISTS local_username ON users (LOWER(username)) WHERE password_hash IS NOT NULL`,
	`CREATE TABLE IF NOT EXISTS auth_settings (
		id INTEGER PRIMARY KEY CHECK (id = 1), owner TEXT NOT NULL REFERENCES users(id),
		anonymous BOOLEAN NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS sessions (
		digest TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		expires BIGINT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS api_tokens (
		id TEXT PRIMARY KEY, user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
		name TEXT NOT NULL, digest TEXT UNIQUE NOT NULL, created BIGINT NOT NULL
	)`,
	`CREATE TABLE IF NOT EXISTS oidc_flows (
		digest TEXT PRIMARY KEY, state TEXT NOT NULL,
		expires BIGINT NOT NULL
	)`,
}

// Local usernames are ASCII. Fold I first because Turkish and Azeri locales
// lowercase it to a dotless ı. Keep the login lookup identical to the index.
const localUsernameKey = `LOWER(REPLACE(username, 'I', 'i'))`
const LocalUsernameIndex = `CREATE UNIQUE INDEX local_username ON users (` + localUsernameKey + `) WHERE password_hash IS NOT NULL`

var UsernameMigration = []string{`DROP INDEX local_username`, LocalUsernameIndex}

var SuspensionMigration = []string{`ALTER TABLE users ADD COLUMN suspended BOOLEAN NOT NULL DEFAULT FALSE`}

var TokenAccessMigration = []string{`ALTER TABLE api_tokens ADD COLUMN read_only BOOLEAN NOT NULL DEFAULT FALSE`}

type User struct {
	TokenReadOnly bool `json:"-"`

	ID        string `json:"id"`
	Username  string `json:"username"`
	Admin     bool   `json:"admin"`
	Local     bool   `json:"local"`
	Owner     bool   `json:"owner"`
	Suspended bool   `json:"suspended"`
}

type Session struct {
	SetupRequired     bool   `json:"setupRequired"`
	SetupKeyRequired  bool   `json:"setupKeyRequired"`
	Open              bool   `json:"open"`
	Anonymous         bool   `json:"anonymous"`
	Ended             bool   `json:"sessionEnded,omitempty"`
	OIDC              bool   `json:"oidc"`
	OIDCRedirectURI   string `json:"oidcRedirectURI,omitempty"`
	MCP               bool   `json:"mcp"`
	User              *User  `json:"user"`
	DirectoryRevision string `json:"directoryRevision,omitempty"`
	UsageRevision     string `json:"usageRevision,omitempty"`
}

type Service struct {
	read, write *sql.DB
	secure      bool
	setupKey    string
	oidc        oidcConfig
	proxies     trustedProxies
	setups      *throttle
	logins      *throttle
	loginPairs  *throttle
	usernames   *throttle
	knownLogins *throttle
	loginLog    *rate.Limiter
	limited     atomic.Uint64
	hashes      chan struct{}
	renewals    renewals
}

var ErrUnauthorized = errors.New("invalid API token")

func New(ctx context.Context, read, write *sql.DB, baseURL string) (*Service, error) {
	proxies, err := parseProxies(os.Getenv("WAYSTONE_TRUSTED_PROXIES"))
	if err != nil {
		return nil, err
	}
	s := &Service{
		read: read, write: write,
		setupKey: os.Getenv("WAYSTONE_SETUP_KEY"),
		secure:   strings.HasPrefix(strings.ToLower(baseURL), "https://"),
		proxies:  proxies,
		setups:   newThrottle(1, 12),
		// Leave room in the account budget for sign-ins from another network.
		logins:     newThrottle(2, 24),
		loginPairs: newThrottle(0.25, 4),
		usernames:  newThrottle(0.5, 6),
		// Browsers that signed in to an account before share this allowance, so
		// wrong passwords from strangers cannot use it up.
		knownLogins: newThrottle(0.25, 4),
		loginLog:    rate.NewLimiter(rate.Every(time.Minute), 1),
		hashes:      make(chan struct{}, 2),
		renewals:    renewals{pending: map[string]bool{}, warnings: rate.NewLimiter(rate.Every(time.Minute), 1)},
	}
	if err := s.oidc.configure(baseURL); err != nil {
		return nil, err
	}
	// Without the group setting nobody signs in again to lose the role it gave.
	if s.oidc.admins == "" {
		if _, err := write.ExecContext(ctx, "UPDATE users SET admin=FALSE WHERE issuer IS NOT NULL AND admin"); err != nil {
			return nil, err
		}
	}
	// Sweep credentials left over from previous runs, including pending sign-ins.
	for _, q := range []string{sweepSessions, "DELETE FROM oidc_flows WHERE expires <= $1"} {
		if _, err := write.ExecContext(ctx, q, time.Now().Unix()); err != nil {
			return nil, err
		}
	}
	return s, nil
}

func (s *Service) Routes(r chi.Router, describe func(*Session)) {
	r.Get("/api/session", func(w http.ResponseWriter, r *http.Request) {
		s.session(w, r, describe)
	})
	r.Post("/api/setup", s.setup)
	r.Post("/api/login", s.login)
	r.Post("/api/logout", s.logout)
	r.Put("/api/password", s.browser(false, perAccount(s.password)))
	r.Put("/api/settings", s.browser(true, perAccount(s.settings)))
	r.Get("/api/users", s.browser(true, s.users))
	r.Post("/api/users", s.browser(true, perAccount(s.addUser)))
	r.Put("/api/users/{id}/suspension", s.browser(true, s.suspension))
	r.Delete("/api/users/{id}", s.browser(true, s.deleteUser))
	r.Get("/api/tokens", s.browser(false, s.tokens))
	r.Post("/api/tokens", s.browser(false, s.addToken))
	r.Delete("/api/tokens/{id}", s.browser(false, s.deleteToken))
	r.Get("/auth/oidc", s.startOIDC)
	r.Get("/auth/callback", s.callback)
}

func failure(w http.ResponseWriter, err error) {
	if errors.Is(err, ErrUnauthorized) {
		httpjson.Error(w, 401, "Invalid API token")
		return
	}
	if !errors.Is(err, context.Canceled) {
		slog.Error("account operation failed", "type", fmt.Sprintf("%T", err))
	}
	httpjson.Error(w, 500, httpjson.ServerFailure)
}

func (s *Service) browser(admin bool, handle accountHandler) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "" {
			httpjson.Error(w, 403, "Use a browser session to manage accounts")
			return
		}
		session, err := s.Session(r)
		if err != nil {
			failure(w, err)
		} else if session.User == nil {
			httpjson.Error(w, 401, "Sign in first")
		} else if admin && !session.User.Admin {
			httpjson.Error(w, 403, "Administrator required")
		} else {
			handle(w, r, session)
		}
	}
}

func digest(value string) string {
	h := sha256.Sum256([]byte(value))
	return hex.EncodeToString(h[:])
}

// $1 is the current time. Only a new group check can renew SSO administrator
// rights, even when the caller uses a long-lived API token.
const effectiveAdmin = `(u.admin AND (u.issuer IS NULL OR u.oidc_admin_until > $1))`
const userFields = `u.id, u.username, ` + effectiveAdmin + `, u.password_hash IS NOT NULL, u.id = (SELECT owner FROM auth_settings WHERE id = 1)`

// Bearer never falls back to cookies or an open installation's default owner.
func (s *Service) Bearer(r *http.Request) (*User, error) {
	parts := strings.Fields(r.Header.Get("Authorization"))
	if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || !strings.HasPrefix(parts[1], "ws_") {
		return nil, ErrUnauthorized
	}
	var u User
	err := s.read.QueryRowContext(r.Context(), `SELECT `+userFields+`, t.read_only
		FROM users u JOIN api_tokens t ON t.user_id = u.id
		WHERE t.digest = $2 AND NOT u.suspended AND (u.issuer IS NULL OR u.issuer = $3)`, time.Now().Unix(), digest(parts[1]), s.oidc.issuer).
		Scan(&u.ID, &u.Username, &u.Admin, &u.Local, &u.Owner, &u.TokenReadOnly)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, ErrUnauthorized
	}
	if err != nil {
		return nil, err
	}
	return &u, nil
}

func (s *Service) Session(r *http.Request) (Session, error) {
	var session Session
	var token string
	if c, err := r.Cookie(s.cookieName(r, "waystone")); err == nil {
		token = digest(c.Value)
	}
	var user User
	var expires, ends int64
	now := time.Now()
	// Read settings and the current identity together on every request, including redirects.
	err := s.read.QueryRowContext(r.Context(), `SELECT a.anonymous, owner.password_hash IS NULL,
		COALESCE(u.id,''), COALESCE(u.username,''), COALESCE(`+effectiveAdmin+`,FALSE),
		u.password_hash IS NOT NULL, COALESCE(u.id=a.owner,FALSE),
		COALESCE(s.expires,0), COALESCE(s.ends,0)
		FROM auth_settings a JOIN users owner ON a.owner=owner.id
		LEFT JOIN sessions s ON s.digest=$2
		LEFT JOIN users u ON u.id=CASE WHEN owner.password_hash IS NULL THEN a.owner WHEN s.expires>$1 THEN s.user_id END
			AND NOT u.suspended AND (u.issuer IS NULL OR u.issuer=$3)
		WHERE a.id=1`, now.Unix(), token, s.oidc.issuer).
		Scan(&session.Anonymous, &session.Open, &user.ID, &user.Username, &user.Admin, &user.Local, &user.Owner, &expires, &ends)
	if errors.Is(err, sql.ErrNoRows) {
		session.SetupRequired = true
		session.SetupKeyRequired = s.setupKey != ""
		return session, nil
	}
	if err != nil {
		return session, err
	}
	session.OIDC = !session.Open && s.oidc.issuer != ""
	if r.Header.Get("Authorization") != "" {
		session.User, err = s.Bearer(r)
	} else if user.ID != "" {
		session.User = &user
		if !session.Open {
			s.used(token, expires, ends, now)
		}
	} else {
		session.Ended = expires != 0 && expires <= now.Unix()
	}
	return session, err
}

func (s *Service) session(w http.ResponseWriter, r *http.Request, describe func(*Session)) {
	session, err := s.Session(r)
	if err != nil {
		failure(w, err)
		return
	}
	if describe != nil {
		describe(&session)
	}
	if session.User != nil && session.User.Admin {
		session.OIDCRedirectURI = s.oidc.client.RedirectURL
	}
	httpjson.Write(w, 200, session)
}

func (s *Service) cookieName(r *http.Request, name string) string {
	if s.secure || r.TLS != nil {
		return "__Host-" + name
	}
	return name
}

func (s *Service) cookie(w http.ResponseWriter, r *http.Request, name, value string, age int) {
	http.SetCookie(w, &http.Cookie{
		Name: s.cookieName(r, name), Value: value, Path: "/", MaxAge: age, HttpOnly: true,
		Secure: s.secure || r.TLS != nil, SameSite: http.SameSiteLaxMode,
	})
}

// Commit the account change and new session together, then release its secret.
func (s *Service) signIn(w http.ResponseWriter, r *http.Request, tx *sql.Tx, id string) error {
	now := time.Now()
	if _, err := tx.ExecContext(r.Context(), sweepSessions, now.Unix()); err != nil {
		return err
	}
	var hash sql.NullString
	if err := tx.QueryRowContext(r.Context(), "SELECT password_hash FROM users WHERE id = $1", id).Scan(&hash); err != nil {
		return err
	}
	token := rand.Text()
	if _, err := tx.ExecContext(r.Context(), "INSERT INTO sessions(digest, user_id, expires, ends) VALUES($1,$2,$3,$4)",
		digest(token), id, now.Add(idleLifetime).Unix(), now.Add(maxLifetime).Unix()); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	s.cookie(w, r, "waystone", token, int(maxLifetime.Seconds()))
	if hash.Valid {
		s.cookie(w, r, "waystone_known", id+"."+knownBrowserKey(id, hash.String), 365*24*60*60)
	}
	return nil
}

func (s *Service) logout(w http.ResponseWriter, r *http.Request) {
	if !httpjson.Read(w, r, &struct{}{}) {
		return
	}
	if c, err := r.Cookie(s.cookieName(r, "waystone")); err == nil {
		if _, err := s.write.ExecContext(r.Context(), "DELETE FROM sessions WHERE digest = $1", digest(c.Value)); err != nil {
			failure(w, err)
			return
		}
	}
	s.cookie(w, r, "waystone", "", -1)
	w.WriteHeader(204)
}
