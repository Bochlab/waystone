package auth

import (
	"crypto/rand"
	"database/sql"
	"errors"
	"log/slog"
	"net/http"
	"strings"
	"time"
	"unicode"
	"unicode/utf8"

	"github.com/go-chi/chi/v5"

	"github.com/bochlab/waystone/internal/httpjson"
)

type tokenInfo struct {
	ReadOnly  bool      `json:"readOnly"`
	ID        string    `json:"id"`
	Name      string    `json:"name"`
	CreatedAt time.Time `json:"createdAt"`
}

func (s *Service) tokens(w http.ResponseWriter, r *http.Request, session Session) {
	rows, err := s.read.QueryContext(r.Context(), `SELECT id, name, created, read_only FROM api_tokens
		WHERE user_id = $1 ORDER BY created DESC, id`, session.User.ID)
	if err != nil {
		failure(w, err)
		return
	}
	defer rows.Close()
	list := []tokenInfo{}
	for rows.Next() {
		var token tokenInfo
		var created int64
		if err := rows.Scan(&token.ID, &token.Name, &created, &token.ReadOnly); err != nil {
			failure(w, err)
			return
		}
		token.CreatedAt = time.Unix(created, 0).UTC()
		list = append(list, token)
	}
	if err := rows.Err(); err != nil {
		failure(w, err)
		return
	}
	httpjson.Write(w, 200, list)
}

func (s *Service) addToken(w http.ResponseWriter, r *http.Request, session Session) {
	var in struct {
		Name     string `json:"name"`
		ReadOnly bool   `json:"readOnly"`
	}
	if !httpjson.Read(w, r, &in) {
		return
	}
	name := strings.TrimSpace(in.Name)
	if name == "" || utf8.RuneCountInString(name) > 64 || strings.IndexFunc(name, unicode.IsControl) >= 0 {
		httpjson.Error(w, 400, "Use 1–64 printable characters for the token name")
		return
	}
	tx, err := s.write.BeginTx(r.Context(), nil)
	if err != nil {
		failure(w, err)
		return
	}
	defer tx.Rollback()
	// Serialize issuance with suspension, recovery and switching away from open mode.
	var id string
	err = tx.QueryRowContext(r.Context(), `UPDATE users SET admin=admin
		WHERE id=$1 AND NOT suspended AND (NOT $2 OR (password_hash IS NULL AND issuer IS NULL))
		RETURNING id`, session.User.ID, session.Open).Scan(&id)
	if err == nil && !session.Open {
		cookie, e := r.Cookie(s.cookieName(r, "waystone"))
		if e != nil {
			httpjson.Error(w, 401, "Sign in first")
			return
		}
		err = tx.QueryRowContext(r.Context(), `SELECT user_id FROM sessions WHERE user_id=$1 AND digest=$2 AND expires>$3`,
			id, digest(cookie.Value), time.Now().Unix()).Scan(&id)
	}
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 401, "Sign in first")
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	token := "ws_" + rand.Text()
	_, err = tx.ExecContext(r.Context(), `INSERT INTO api_tokens(id, user_id, name, digest, created, read_only)
		VALUES($1,$2,$3,$4,$5,$6)`, rand.Text(), session.User.ID, name, digest(token), time.Now().Unix(), in.ReadOnly)
	if err == nil {
		err = tx.Commit()
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "token.create", "actor", session.User.ID)
	httpjson.Write(w, 201, map[string]string{"token": token})
}

func (s *Service) deleteToken(w http.ResponseWriter, r *http.Request, session Session) {
	id := chi.URLParam(r, "id")
	err := s.write.QueryRowContext(r.Context(), "DELETE FROM api_tokens WHERE id = $1 AND user_id = $2 RETURNING id",
		id, session.User.ID).Scan(&id)
	if errors.Is(err, sql.ErrNoRows) {
		httpjson.Error(w, 404, "Token not found")
		return
	}
	if err != nil {
		failure(w, err)
		return
	}
	slog.Info("authentication changed", "action", "token.revoke", "actor", session.User.ID)
	w.WriteHeader(204)
}
