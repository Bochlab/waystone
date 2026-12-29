package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"crypto/subtle"
	"database/sql"
	"encoding/hex"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/alexedwards/argon2id"
	"github.com/go-chi/chi/v5"

	"github.com/bochlab/waystone/internal/httpjson"
)

type credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

var localName = regexp.MustCompile(`^[a-zA-Z0-9._@-]{1,64}$`)

var hashParams = &argon2id.Params{
	Memory: 19 * 1024, Iterations: 2, Parallelism: 1, SaltLength: 16, KeyLength: 32,
}

func validatePassword(password string) error {
	if !utf8.ValidString(password) || utf8.RuneCountInString(password) < 12 || len(password) > 1024 {
		return errors.New("Use at least 12 characters and at most 1024 bytes for the password")
	}
	return nil
}

func (s *Service) hash(w http.ResponseWriter, c credentials) (string, bool) {
	if !localName.MatchString(c.Username) {
		httpjson.Error(w, 400, "Use 1–64 letters, digits, dots, underscores, @ or hyphens for the username")
		return "", false
	}
	if err := validatePassword(c.Password); err != nil {
		httpjson.Error(w, 400, err.Error())
		return "", false
	}
	if !s.beginHash(w) {
		return "", false
	}
	defer s.endHash()
	hash, err := argon2id.CreateHash(c.Password, hashParams)
	if err != nil {
		failure(w, err)
		return "", false
	}
	return hash, true
}

func (s *Service) setup(w http.ResponseWriter, r *http.Request) {
	if !s.setups.allow(s.proxies.client(r), time.Now()) {
		retryLater(w, "2")
		return
	}
	var in struct {
		credentials
		Open      bool   `json:"open"`
		Anonymous bool   `json:"anonymous"`
		SetupKey  string `json:"setupKey"`
	}
	if !httpjson.Read(w, r, &in) {
		return
	}
	if s.setupKey != "" && subtle.ConstantTimeCompare([]byte(in.SetupKey), []byte(s.setupKey)) != 1 {
		httpjson.Error(w, 403, "Incorrect setup key")
		return
	}
	session, err := s.Session(r)
	if err != nil {
		failure(w, err)
		return
	}
	if !session.SetupRequired {
		httpjson.Error(w, 409, "Setup already completed")
		return
	}
	id := rand.Text()
	var hash *string
	if in.Open {
		in.Username = "Owner"
	} else {
		passwordHash, ok := s.hash(w, in.credentials)
		if !ok {
			return
		}
		hash = &passwordHash
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	// The singleton settings row makes concurrent first-run requests atomic.
	err = tx.QueryRowContext(r.Context(), `INSERT INTO users(id, username, admin, password_hash)
		VALUES($1,$2,TRUE,$3) ON CONFLICT DO NOTHING RETURNING id`, id, in.Username, hash).Scan(&id)
	if err == nil {
		err = tx.QueryRowContext(r.Context(), `INSERT INTO auth_settings(id, owner, anonymous)
			VALUES(1,$1,$2) ON CONFLICT DO NOTHING RETURNING owner`, id, in.Anonymous).Scan(&id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 409, "Setup already completed")
		return
	}
	if err == nil {
		if in.Open {
			err = tx.Commit()
		} else {
			err = s.signIn(w, r, tx, id)
		}
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "setup", "actor", id, "open", in.Open, "anonymous", in.Anonymous)
	w.WriteHeader(204)
}

func invalidCredentials(w http.ResponseWriter) {
	slog.Warn("local sign-in failed", "stage", "credentials")
	httpjson.Error(w, 401, "Incorrect username or password")
}

func (s *Service) limitLogin(w http.ResponseWriter) {
	s.limited.Add(1)
	if s.loginLog.Allow() {
		slog.Warn("local sign-in throttled", "attempts", s.limited.Swap(0))
	}
	retryLater(w, "4")
}

// knownBrowserKey proves that a browser signed in to this account before. It
// grants nothing but its own allowance of password attempts. The random salt in
// the password hash makes it impossible to guess the password from this key, and
// a new password makes every old key useless.
func knownBrowserKey(id, passwordHash string) string {
	mac := hmac.New(sha256.New, []byte(passwordHash))
	mac.Write([]byte("known browser\x00" + id))
	return hex.EncodeToString(mac.Sum(nil))
}

// knownBrowser returns the lowercase username this browser signed in to before.
func (s *Service) knownBrowser(r *http.Request) (string, error) {
	c, err := r.Cookie(s.cookieName(r, "waystone_known"))
	if err != nil {
		return "", nil
	}
	id, key, _ := strings.Cut(c.Value, ".")
	var name, hash string
	err = s.read.QueryRowContext(r.Context(), `SELECT username, password_hash FROM users
		WHERE id = $1 AND password_hash IS NOT NULL AND NOT suspended`, id).Scan(&name, &hash)
	if errors.Is(err, sql.ErrNoRows) {
		return "", nil
	}
	if err != nil || !hmac.Equal([]byte(key), []byte(knownBrowserKey(id, hash))) {
		return "", err
	}
	return strings.ToLower(name), nil
}

func (s *Service) login(w http.ResponseWriter, r *http.Request) {
	client := s.proxies.client(r)
	known, err := s.knownBrowser(r)
	if err != nil {
		failure(w, err)
		return
	}
	if known == "" && !s.logins.allow(client, time.Now()) {
		s.limitLogin(w)
		return
	}
	var c credentials
	if !httpjson.Read(w, r, &c) {
		return
	}
	var name, id, hash string
	if localName.MatchString(c.Username) {
		name = strings.ToLower(c.Username)
	}
	now := time.Now()
	var allowed bool
	if known != "" && known == name {
		allowed = s.knownLogins.allow(name, now)
	} else {
		// A browser known for one account gets no extra attempts at another.
		allowed = (known == "" || s.logins.allow(client, now)) &&
			s.loginPairs.allow(client+"\x00"+name, now) && s.usernames.allow(name, now)
	}
	if !allowed {
		s.limitLogin(w)
		return
	}
	if name != "" && len(c.Password) <= 1024 {
		err := s.read.QueryRowContext(r.Context(), `SELECT id, password_hash FROM users
			WHERE `+localUsernameKey+` = $1 AND password_hash IS NOT NULL AND NOT suspended`, name).Scan(&id, &hash)
		if err != nil && !errors.Is(err, sql.ErrNoRows) {
			failure(w, err)
			return
		}
	}
	if !s.beginHash(w) {
		return
	}
	// Keep password checks expensive for unknown usernames too.
	var ok bool
	if id == "" {
		_, err = argon2id.CreateHash("invalid", hashParams)
	} else {
		ok, err = argon2id.ComparePasswordAndHash(c.Password, hash)
	}
	s.endHash()
	if err != nil {
		failure(w, err)
		return
	}
	if !ok {
		invalidCredentials(w)
		return
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	// Serialize with password changes so a replaced password cannot mint a session.
	err = tx.QueryRowContext(r.Context(), `UPDATE users SET admin = admin
		WHERE id = $1 AND password_hash = $2 AND NOT suspended RETURNING id`, id, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		invalidCredentials(w)
		return
	}
	if err == nil {
		err = s.signIn(w, r, tx, id)
	}
	if err != nil {
		failure(w, err)
		return
	}
	w.WriteHeader(204)
}

func (s *Service) password(w http.ResponseWriter, r *http.Request, session Session) {
	if !session.User.Local {
		httpjson.Error(w, 403, "Only local accounts have passwords")
		return
	}
	var in struct {
		Current  string `json:"currentPassword"`
		Password string `json:"password"`
	}
	if !httpjson.Read(w, r, &in) {
		return
	}
	id := session.User.ID
	var old string
	err := s.read.QueryRowContext(r.Context(), "SELECT password_hash FROM users WHERE id = $1", id).Scan(&old)
	if err != nil {
		failure(w, err)
		return
	}
	if !s.beginHash(w) {
		return
	}
	ok, err := argon2id.ComparePasswordAndHash(in.Current, old)
	s.endHash()
	if err != nil {
		failure(w, err)
		return
	}
	if !ok {
		httpjson.Error(w, 403, "Incorrect current password")
		return
	}
	hash, ok := s.hash(w, credentials{session.User.Username, in.Password})
	if !ok {
		return
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(r.Context(), `UPDATE users SET password_hash = $1
		WHERE id = $2 AND password_hash = $3 AND NOT suspended RETURNING id`, hash, id, old).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 409, "Account changed. Sign in again.")
		return
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM sessions WHERE user_id = $1", id)
	}
	if err == nil {
		err = s.signIn(w, r, tx, id)
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "password", "actor", id)
	w.WriteHeader(204)
}

func (s *Service) settings(w http.ResponseWriter, r *http.Request, session Session) {
	var in struct {
		credentials
		Anonymous *bool `json:"anonymous"`
	}
	if !httpjson.Read(w, r, &in) {
		return
	}
	if in.Anonymous == nil {
		httpjson.Error(w, 400, "Choose whether to allow anonymous resolution")
		return
	}
	if in.Username == "" && in.Password == "" {
		_, err := s.write.ExecContext(r.Context(), "UPDATE auth_settings SET anonymous = $1 WHERE id = 1", *in.Anonymous)
		if err != nil {
			failure(w, err)
			return
		}
		slog.Info("authentication changed", "action", "settings", "actor", session.User.ID, "open", session.Open, "anonymous", *in.Anonymous)
		w.WriteHeader(204)
		return
	}
	if !session.Open {
		httpjson.Error(w, 400, "Authentication is already enabled")
		return
	}
	hash, ok := s.hash(w, in.credentials)
	if !ok {
		return
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	id := session.User.ID
	err = tx.QueryRowContext(r.Context(), `UPDATE users SET username = $1, password_hash = $2
		WHERE id = $3 AND password_hash IS NULL AND issuer IS NULL RETURNING id`, in.Username, hash, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 409, "Authentication is already enabled")
		return
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), "UPDATE auth_settings SET anonymous = $1 WHERE id = 1", *in.Anonymous)
	}
	if err == nil {
		_, err = tx.ExecContext(r.Context(), "DELETE FROM api_tokens WHERE user_id = $1", id)
	}
	if err == nil {
		err = s.signIn(w, r, tx, id)
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "settings", "actor", id, "open", false, "anonymous", *in.Anonymous)
	w.WriteHeader(204)
}

func (s *Service) users(w http.ResponseWriter, r *http.Request, _ Session) {
	rows, err := s.read.QueryContext(r.Context(), "SELECT "+userFields+",u.suspended FROM users u ORDER BY LOWER(u.username), u.id", time.Now().Unix())
	if err != nil {
		failure(w, err)
		return
	}
	defer rows.Close()
	users := []User{}
	for rows.Next() {
		var u User
		if err := rows.Scan(&u.ID, &u.Username, &u.Admin, &u.Local, &u.Owner, &u.Suspended); err != nil {
			failure(w, err)
			return
		}
		users = append(users, u)
	}
	if err := rows.Err(); err != nil {
		failure(w, err)
		return
	}
	httpjson.Write(w, 200, users)
}

func (s *Service) addUser(w http.ResponseWriter, r *http.Request, session Session) {
	if session.Open {
		httpjson.Error(w, 403, "Enable authentication before adding users")
		return
	}
	var in struct {
		credentials
		Admin bool `json:"admin"`
	}
	if !httpjson.Read(w, r, &in) {
		return
	}
	hash, ok := s.hash(w, in.credentials)
	if !ok {
		return
	}
	user := User{ID: rand.Text(), Username: in.Username, Admin: in.Admin, Local: true}
	err := s.write.QueryRowContext(r.Context(), `INSERT INTO users(id, username, password_hash, admin)
		VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING RETURNING id`, user.ID, user.Username, hash, user.Admin).Scan(&user.ID)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 409, "That username is already in use")
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "user.create", "actor", session.User.ID, "target", user.ID, "admin", user.Admin)
	httpjson.Write(w, 201, user)
}

func (s *Service) deleteUser(w http.ResponseWriter, r *http.Request, session Session) {
	id := chi.URLParam(r, "id")
	if id == session.User.ID {
		httpjson.Error(w, 403, "You cannot delete your own account")
		return
	}
	err := s.write.QueryRowContext(r.Context(), `DELETE FROM users
		WHERE id = $1 AND id <> (SELECT owner FROM auth_settings WHERE id = 1) RETURNING id`, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 404, "User not found or protected owner")
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "user.delete", "actor", session.User.ID, "target", id)
	w.WriteHeader(204)
}

// RecoverOwner is only for the local operator command.
func RecoverOwner(ctx context.Context, db *sql.DB, password string) error {
	if err := validatePassword(password); err != nil {
		return err
	}
	hash, err := argon2id.CreateHash(password, hashParams)
	if err != nil {
		return err
	}
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	var id string
	err = tx.QueryRowContext(ctx, `UPDATE users SET password_hash=$1
 WHERE id=(SELECT owner FROM auth_settings WHERE id=1) AND admin AND issuer IS NULL
 AND password_hash IS NOT NULL RETURNING id`, hash).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		return errors.New("recovery requires an initialized, password-protected installation")
	}
	if err != nil {
		return err
	}
	if err = revokeCredentials(ctx, tx, id); err != nil {
		return err
	}
	return tx.Commit()
}

func revokeCredentials(ctx context.Context, tx *sql.Tx, id string) error {
	if _, err := tx.ExecContext(ctx, "DELETE FROM sessions WHERE user_id=$1", id); err != nil {
		return err
	}
	_, err := tx.ExecContext(ctx, "DELETE FROM api_tokens WHERE user_id=$1", id)
	return err
}

func (s *Service) suspension(w http.ResponseWriter, r *http.Request, session Session) {
	var input struct {
		Suspended *bool `json:"suspended"`
	}
	if !httpjson.Read(w, r, &input) {
		return
	}
	if input.Suspended == nil {
		httpjson.Error(w, 400, "Choose suspend or reactivate")
		return
	}
	id := chi.URLParam(r, "id")
	if id == session.User.ID {
		httpjson.Error(w, 403, "You cannot suspend your own account")
		return
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	err = tx.QueryRowContext(r.Context(), `UPDATE users SET suspended=$1
 WHERE id=$2 AND id<>(SELECT owner FROM auth_settings WHERE id=1) RETURNING id`, *input.Suspended, id).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 404, "User not found or protected owner")
		return
	}
	if err == nil && *input.Suspended {
		err = revokeCredentials(r.Context(), tx, id)
	}
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "user.suspension", "actor", session.User.ID, "target", id, "suspended", *input.Suspended)
	w.WriteHeader(204)
}
