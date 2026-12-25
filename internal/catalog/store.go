package catalog

import (
	"context"
	"crypto/rand"
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"golang.org/x/time/rate"
)

type Store struct {
	DB        *Database
	visits    *visits
	revisions *revisions
}

func NewStore(db *Database) Store {
	return Store{
		DB:        db,
		visits:    &visits{warnings: rate.NewLimiter(rate.Every(time.Minute), 1)},
		revisions: &revisions{tokens: make(map[string]string)},
	}
}

// Only opaque refresh tokens live here. Evicting one costs a full dashboard
// refresh. The redirect and authorization paths always read the database.
// The tokens are held in memory, so each database needs exactly one Waystone
// process. A second one would not notice changes made by the first.
type revisions struct {
	mu     sync.Mutex
	tokens map[string]string
	usage  string
}

type Revision struct{ Directory, Usage string }

func (s Store) Revision(user string) Revision {
	r := s.revisions
	r.mu.Lock()
	defer r.mu.Unlock()
	if r.tokens[user] == "" {
		if len(r.tokens) >= 1024 {
			clear(r.tokens)
		}
		r.tokens[user] = rand.Text()
	}
	if r.usage == "" {
		r.usage = rand.Text()
	}
	return Revision{r.tokens[user], r.usage}
}

func (s Store) changed(scope string) {
	r := s.revisions
	r.mu.Lock()
	defer r.mu.Unlock()
	if scope == "" {
		clear(r.tokens)
	} else {
		delete(r.tokens, scope)
	}
}

type reader interface {
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
}

func (s Store) transaction(ctx context.Context, scope string, fn func(*sql.Tx) error) error {
	if err := s.write(ctx, fn); err != nil {
		return err
	}
	s.changed(scope)
	return nil
}

func (s Store) write(ctx context.Context, fn func(*sql.Tx) error) error {
	tx, err := s.DB.Write.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if err = fn(tx); err != nil {
		// A concurrent rename can invalidate a provider after the existence check.
		if providerKeyConflict(err) {
			return &Problem{409, "The provider changed. Refresh the provider list and try again."}
		}
		return err
	}
	return tx.Commit()
}

func eachProvider(ctx context.Context, db reader, visit func(Provider) error) error {
	rows, err := db.QueryContext(ctx, "SELECT id,key,name,template,enabled,uses,NULLIF(icon,''),edit_version FROM providers ORDER BY key")
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		var p Provider
		if err := rows.Scan(&p.ID, &p.Key, &p.Name, &p.Template, &p.Enabled, &p.Uses, &p.Icon, &p.EditVersion); err != nil {
			return err
		}
		if err := visit(p); err != nil {
			return err
		}
	}
	return rows.Err()
}

func providers(ctx context.Context, db reader) ([]Provider, error) {
	result := []Provider{}
	err := eachProvider(ctx, db, func(p Provider) error {
		result = append(result, p)
		return nil
	})
	return result, err
}

func (s Store) Providers(ctx context.Context) ([]Provider, error) { return providers(ctx, s.DB.Read) }

func (s Store) SaveProvider(ctx context.Context, user auth.User, id string, p Provider) (Provider, error) {
	if user.TokenReadOnly {
		return Provider{}, readOnly
	}
	if !user.Admin {
		return Provider{}, forbidden
	}
	err := s.transaction(ctx, "", func(tx *sql.Tx) error { return s.saveProvider(ctx, tx, id, &p) })
	if err == nil {
		slog.Info("catalog changed", "action", "provider.save", "actor", user.ID, "target", p.ID)
	}
	return p, err
}

var staleEdit = &Problem{409, "This entry changed. Nothing was saved. Compare your draft with the latest entry before trying again."}

func (s Store) saveProvider(ctx context.Context, tx *sql.Tx, id string, p *Provider) error {
	if err := p.validate(); err != nil {
		return err
	}
	if id == "go" && p.Key != "go" {
		return invalid("The default provider must keep the key go.")
	}
	p.ID = id
	p.Uses = 0
	var err error
	if id == "" {
		p.ID = rand.Text()
		p.EditVersion = new(int64(1))
		_, err = tx.ExecContext(ctx, "INSERT INTO providers(id,key,name,template,enabled,icon) VALUES($1,$2,$3,$4,$5,COALESCE($6,''))", p.ID, p.Key, p.Name, p.Template, p.Enabled, p.Icon)
	} else {
		// Read the key this write will replace, even if another rename is
		// still committing. SQLite already starts an immediate transaction.
		query := "SELECT key FROM providers WHERE id=$1"
		if s.Engine() == "PostgreSQL" {
			query += " FOR UPDATE"
		}
		var oldKey string
		err = tx.QueryRowContext(ctx, query, id).Scan(&oldKey)
		if err == nil {
			err = tx.QueryRowContext(ctx, `UPDATE providers SET key=$1,name=$2,template=$3,enabled=$4,icon=COALESCE($6,icon),edit_version=edit_version+1
 WHERE id=$5 AND edit_version=COALESCE($7,edit_version) RETURNING uses,NULLIF(icon,''),edit_version`,
				p.Key, p.Name, p.Template, p.Enabled, id, p.Icon, p.EditVersion).Scan(&p.Uses, &p.Icon, &p.EditVersion)
			if errors.Is(err, sql.ErrNoRows) && p.EditVersion != nil {
				return staleEdit
			}
			if err == nil && oldKey != p.Key {
				// The foreign key cascades this edit to every shortcut under the renamed provider.
				_, err = tx.ExecContext(ctx, "UPDATE shortcuts SET edit_version=edit_version+1 WHERE provider=$1", p.Key)
			}
		}
	}
	if uniqueViolation(err) {
		return &Problem{409, "That provider key already exists."}
	}
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	return err
}

func (s Store) DeleteProvider(ctx context.Context, user auth.User, id string) error {
	if user.TokenReadOnly {
		return readOnly
	}
	if !user.Admin {
		return forbidden
	}
	if id == "go" {
		return invalid("The default provider cannot be deleted.")
	}
	result, err := s.DB.Write.ExecContext(ctx, `DELETE FROM providers WHERE id=$1 AND NOT EXISTS (SELECT 1 FROM shortcuts WHERE provider=providers.key)`, id)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		var exists bool
		if err = s.DB.Read.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM providers WHERE id=$1)", id).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return missing
		}
		return &Problem{409, "Move or delete all shortcuts under this provider first. Personal shortcuts of other people count too. You can also turn the provider off instead."}
	}
	s.changed("")
	slog.Info("catalog changed", "action", "provider.delete", "actor", user.ID, "target", id)
	return nil
}

const shortcutColumns = `s.id,s.provider,s.keyword,s.name,s.url,s.aliases,s.category,s.tags,s.owner IS NOT NULL,
 EXISTS(SELECT 1 FROM favorites f WHERE f.shortcut=s.id AND f.user_id=$1),s.uses,s.source,s.stale,NULLIF(s.icon,''),s.edit_version`
const shortcutOrder = " ORDER BY s.provider,s.keyword,s.owner IS NULL,s.id"

// Give each edit two versions so a draft includes the caller's favorite
// without revealing or conflicting with other accounts' preferences.
func shortcutVersion(edit int64, favorite bool) *int64 {
	if favorite {
		return new(edit * 2)
	}
	return new(edit*2 - 1)
}

func scanShortcut(row interface{ Scan(...any) error }) (Shortcut, error) {
	var item Shortcut
	var edit int64
	var aliases, tags string
	err := row.Scan(&item.ID, &item.Provider, &item.Keyword, &item.Name, &item.URL, &aliases, &item.Category, &tags,
		&item.Personal, &item.Favorite, &item.Uses, &item.Source, &item.Stale, &item.Icon, &edit)
	if err == nil {
		item.EditVersion = shortcutVersion(edit, item.Favorite)
		err = json.Unmarshal([]byte(aliases), &item.Aliases)
	}
	if err == nil {
		err = json.Unmarshal([]byte(tags), &item.Tags)
	}
	return item, err
}

const MaxPageSize = 500

// ShortcutsPage returns up to limit matches after skipping offset matching rows.
func (s Store) ShortcutsPage(ctx context.Context, user auth.User, query string, limit, offset int) ([]Shortcut, error) {
	return s.shortcutsPage(ctx, user, query, limit, offset, "")
}

// ShortcutsAfter continues a directory walk from the last visible ID.
func (s Store) ShortcutsAfter(ctx context.Context, user auth.User, after string, limit int) ([]Shortcut, error) {
	return s.shortcutsPage(ctx, user, "", limit, 0, after)
}

func (s Store) shortcutsPage(ctx context.Context, user auth.User, query string, limit, offset int, after string) ([]Shortcut, error) {
	if limit < 1 || limit > MaxPageSize || offset < 0 {
		return nil, invalid(fmt.Sprintf("Use a limit of 1–%d and a non-negative offset.", MaxPageSize))
	}
	if !clean(query, 4096) {
		return nil, invalid("Use at most 4096 bytes of plain text for search.")
	}
	terms := strings.Fields(strings.ToLower(query))
	// NULL owners are shared. A single predicate lets both engines walk the
	// directory index in order instead of sorting two sets on every page.
	sqlText := "SELECT " + shortcutColumns + " FROM shortcuts s WHERE COALESCE(s.owner=$1,TRUE)"
	args := []any{user.ID}
	if after != "" {
		// Binding the position lets SQLite seek by provider and keyword. A
		// row-valued subquery only seeks by provider, often the entire directory.
		var provider, keyword string
		var shared bool
		err := s.DB.Read.QueryRowContext(ctx, `SELECT provider,keyword,owner IS NULL FROM shortcuts
 WHERE id=$1 AND (owner IS NULL OR owner=$2)`, after, user.ID).Scan(&provider, &keyword, &shared)
		if errors.Is(err, sql.ErrNoRows) {
			return nil, &Problem{409, "Directory changed. Reload the page."}
		}
		if err != nil {
			return nil, err
		}
		sqlText += ` AND (s.provider,s.keyword,(s.owner IS NULL),s.id) > ($3,$4,$5,$6)`
		args = append(args, limit, provider, keyword, shared, after)
	}
	sqlText += shortcutOrder
	// Text search applies the offset after matching to preserve Unicode case folding
	// and the same tag and alias semantics on both databases.
	if after != "" {
		sqlText += " LIMIT $2"
	} else if len(terms) == 0 {
		sqlText += " LIMIT $2 OFFSET $3"
		args = append(args, limit, offset)
		offset = 0
	}
	rows, err := s.DB.Read.QueryContext(ctx, sqlText, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []Shortcut{}
nextItem:
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return nil, err
		}
		if len(terms) > 0 {
			text := strings.ToLower(strings.Join([]string{item.Provider, item.Keyword, item.Name, item.URL,
				item.Category, item.Source, strings.Join(item.Tags, " "), strings.Join(item.Aliases, " ")}, " "))
			for _, term := range terms {
				if !strings.Contains(text, term) {
					continue nextItem
				}
			}
		}
		if offset > 0 {
			offset--
			continue
		}
		result = append(result, item)
		if len(result) == limit {
			break
		}
	}
	return result, rows.Err()
}

func (s Store) SaveShortcut(ctx context.Context, user auth.User, id string, item Shortcut) (Shortcut, error) {
	if user.TokenReadOnly {
		return Shortcut{}, readOnly
	}
	scope := ""
	// An admin editing an existing item may be converting a shared entry.
	if item.Personal && (id == "" || !user.Admin) {
		scope = user.ID
	}
	err := s.transaction(ctx, scope, func(tx *sql.Tx) error { return saveShortcut(ctx, tx, user, id, &item, map[string]bool{}) })
	if err == nil && user.Admin {
		slog.Info("catalog changed", "action", "shortcut.save", "actor", user.ID, "target", item.ID)
	}
	return item, err
}

// The limit stops one account from filling a shared server. The number itself is
// not special and can be raised if someone needs more.
const personalLimit = 1000

var quotaExceeded = &Problem{409, fmt.Sprintf("An account can have up to %d personal shortcuts.", personalLimit)}

func checkPersonalLimit(ctx context.Context, tx *sql.Tx, user auth.User, id string, personal bool) error {
	// New shared entries and edits by non-admins cannot change ownership.
	if (id == "" && !personal) || (id != "" && !user.Admin) {
		return nil
	}
	// Serialize additions and visibility changes per account. A separate count
	// sees any preceding commit after PostgreSQL grants the lock. SQLite uses
	// immediate write transactions.
	result, err := tx.ExecContext(ctx, "UPDATE users SET admin=admin WHERE id=$1", user.ID)
	if err != nil {
		return err
	}
	if n, _ := result.RowsAffected(); n == 0 {
		return missing
	}
	if !personal {
		return nil
	}
	if id != "" {
		// At or above the cap, edits to an existing personal entry remain valid.
		var shared bool
		err := tx.QueryRowContext(ctx, `SELECT owner IS NULL FROM shortcuts WHERE id=$1
 AND source='' AND (owner IS NULL OR owner=$2)`, id, user.ID).Scan(&shared)
		if errors.Is(err, sql.ErrNoRows) {
			return missing
		}
		if err != nil || !shared {
			return err
		}
	}
	var full bool
	if err := tx.QueryRowContext(ctx, "SELECT count(*) >= $2 FROM shortcuts WHERE owner=$1", user.ID, personalLimit).Scan(&full); err != nil {
		return err
	}
	if full {
		return quotaExceeded
	}
	return nil
}

func (item *Shortcut) validateManual(user auth.User) error {
	if !item.Personal && !user.Admin {
		return forbidden
	}
	if item.Source != "" || item.Stale {
		return invalid("Discovery fields are read-only.")
	}
	return item.validate()
}

// An import calls this up to 10,000 times in one transaction, and with PostgreSQL
// each query is a round trip. known remembers the providers that were already
// checked. If one is renamed in the meantime, the foreign key still stops the write.
func saveShortcut(ctx context.Context, tx *sql.Tx, user auth.User, id string, item *Shortcut, known map[string]bool) error {
	if err := item.validateManual(user); err != nil {
		return err
	}
	var expected *int64
	saveFavorite := id != "" || item.Favorite // A new entry has no star to remove.
	if id != "" && item.EditVersion != nil {
		var starred bool
		err := tx.QueryRowContext(ctx, `SELECT edit_version, EXISTS(SELECT 1 FROM favorites WHERE shortcut=$1 AND user_id=$2)
 FROM shortcuts WHERE id=$1 AND source='' AND (owner=$2 OR (owner IS NULL AND $3))`, id, user.ID, user.Admin).Scan(&expected, &starred)
		if errors.Is(err, sql.ErrNoRows) {
			return missing
		}
		if err != nil {
			return err
		}
		if *item.EditVersion != *shortcutVersion(*expected, starred) {
			return staleEdit
		}
		// An unrelated edit must not undo a star toggled while this save is in flight.
		saveFavorite = starred != item.Favorite
	}
	if !known[item.Provider] {
		var exists bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM providers WHERE key=$1)", item.Provider).Scan(&exists); err != nil {
			return err
		}
		if !exists {
			return invalid("Unknown provider. Create the provider first.")
		}
		known[item.Provider] = true
	}
	if err := checkPersonalLimit(ctx, tx, user, id, item.Personal); err != nil {
		return err
	}
	owner := ""
	if item.Personal {
		owner = user.ID
	}
	aliases, _ := json.Marshal(item.Aliases)
	tags, _ := json.Marshal(item.Tags)
	item.ID = id
	item.Uses = 0
	if id == "" {
		item.ID = rand.Text()
		item.EditVersion = shortcutVersion(1, item.Favorite)
		_, err := tx.ExecContext(ctx, `INSERT INTO shortcuts(provider,keyword,name,url,aliases,category,tags,owner,id,icon)
 VALUES($1,$2,$3,$4,$5,$6,$7,NULLIF($8,''),$9,COALESCE($10,''))`, item.Provider, item.Keyword, item.Name, item.URL, string(aliases), item.Category, string(tags), owner, item.ID, item.Icon)
		if err != nil {
			return err
		}
	} else {
		var edit int64
		err := tx.QueryRowContext(ctx, `UPDATE shortcuts SET provider=$1,keyword=$2,name=$3,url=$4,aliases=$5,category=$6,tags=$7,owner=NULLIF($8,''),icon=COALESCE($12,icon),edit_version=edit_version+1
 WHERE id=$9 AND source='' AND (owner=$10 OR (owner IS NULL AND $11)) AND edit_version=COALESCE($13,edit_version)
 RETURNING uses,NULLIF(icon,''),edit_version`, item.Provider, item.Keyword, item.Name, item.URL, string(aliases), item.Category, string(tags), owner, id, user.ID, user.Admin, item.Icon, expected).Scan(&item.Uses, &item.Icon, &edit)
		if errors.Is(err, sql.ErrNoRows) {
			if expected != nil {
				return staleEdit
			}
			return missing
		}
		if err != nil {
			return err
		}
		item.EditVersion = shortcutVersion(edit, item.Favorite)
		if _, err = tx.ExecContext(ctx, "DELETE FROM keywords WHERE shortcut=$1", id); err != nil {
			return err
		}
		if item.Personal {
			if _, err = tx.ExecContext(ctx, "DELETE FROM favorites WHERE shortcut=$1 AND user_id<>$2", id, user.ID); err != nil {
				return err
			}
		}
	}
	for _, k := range append([]string{item.Keyword}, item.Aliases...) {
		r, err := tx.ExecContext(ctx, `INSERT INTO keywords(provider,keyword,scope,shortcut) VALUES($1,$2,$3,$4) ON CONFLICT DO NOTHING`, item.Provider, k, owner, item.ID)
		if err != nil {
			return err
		}
		if n, _ := r.RowsAffected(); n == 0 {
			return &Problem{409, "Keyword or alias already taken: " + k}
		}
	}
	if saveFavorite {
		return favorite(ctx, tx, user.ID, item.ID, item.Favorite)
	}
	return nil
}

func (s Store) DeleteShortcut(ctx context.Context, user auth.User, id string) error {
	if user.TokenReadOnly {
		return readOnly
	}
	var scope string
	err := s.DB.Write.QueryRowContext(ctx, `DELETE FROM shortcuts WHERE id=$1 AND (source='' OR stale)
 AND (owner=$2 OR (owner IS NULL AND $3)) RETURNING COALESCE(owner,'')`, id, user.ID, user.Admin).Scan(&scope)
	if errors.Is(err, sql.ErrNoRows) {
		return missing
	}
	if err != nil {
		return err
	}
	s.changed(scope)
	if user.Admin {
		slog.Info("catalog changed", "action", "shortcut.delete", "actor", user.ID, "target", id)
	}
	return nil
}

func favorite(ctx context.Context, tx *sql.Tx, user, id string, value bool) error {
	if !value {
		_, err := tx.ExecContext(ctx, "DELETE FROM favorites WHERE user_id=$1 AND shortcut=$2", user, id)
		return err
	}
	_, err := tx.ExecContext(ctx, "INSERT INTO favorites(user_id,shortcut) VALUES($1,$2) ON CONFLICT DO NOTHING", user, id)
	return err
}

func (s Store) Favorite(ctx context.Context, user auth.User, id string, value bool) error {
	if user.TokenReadOnly {
		return readOnly
	}
	return s.transaction(ctx, user.ID, func(tx *sql.Tx) error {
		var visible bool
		if err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM shortcuts WHERE id=$1 AND (owner IS NULL OR owner=$2))", id, user.ID).Scan(&visible); err != nil {
			return err
		}
		if !visible {
			return missing
		}
		return favorite(ctx, tx, user.ID, id, value)
	})
}
