package catalog

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// DiscoveredShortcut identifies a resource by a stable key within its source.
type DiscoveredShortcut struct {
	Key      string
	Shortcut Shortcut
}

func (s Store) DiscoveredCount(ctx context.Context, source string) (int, error) {
	var count int
	err := s.DB.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM shortcuts WHERE source=$1 AND NOT stale", source).Scan(&count)
	return count, err
}

// SyncDiscovered applies one complete, successful snapshot. An empty snapshot
// retires the source's links. A failed fetch must not call this method.
func (s Store) SyncDiscovered(ctx context.Context, source string, items []DiscoveredShortcut) (int, error) {
	if source != "docker" && source != "kubernetes" {
		return 0, invalid("Unknown discovery source.")
	}
	wanted := discoverySnapshot(items)
	// A visit can change a row after the PostgreSQL snapshot starts.
	for attempt := 1; ; attempt++ {
		skipped, err := s.applyDiscovery(ctx, source, wanted, len(items)-len(wanted))
		if pg, ok := errors.AsType[*pgconn.PgError](err); !ok || pg.Code != "40001" || attempt == 3 || ctx.Err() != nil {
			return skipped, err
		}
	}
}

func (s Store) applyDiscovery(ctx context.Context, source string, wanted map[string]Shortcut, skipped int) (int, error) {
	// A concurrent change must not split the shortcut and keyword mappings.
	tx, err := s.DB.Write.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return 0, err
	}
	defer tx.Rollback()
	current, err := storedDiscovery(ctx, tx, source)
	if err != nil {
		return 0, err
	}
	changed := false
	// Release old keywords first so two resources can exchange names.
	for k, old := range current {
		if old.Stale || old.Keyword == wanted[k].Keyword {
			continue
		}
		changed = true
		if _, err := tx.ExecContext(ctx, "UPDATE shortcuts SET stale=TRUE WHERE id=$1", old.ID); err != nil {
			return 0, err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM keywords WHERE shortcut=$1", old.ID); err != nil {
			return 0, err
		}
	}
	for k, item := range wanted {
		old := current[k]
		claim := old.Stale || old.Keyword != item.Keyword
		if !claim && old.Name == item.Name && old.URL == item.URL && old.Category == item.Category {
			continue
		}
		if claim {
			var taken bool
			err := tx.QueryRowContext(ctx, `SELECT EXISTS(SELECT 1 FROM keywords
 WHERE provider='go' AND scope='' AND keyword=$1)`, item.Keyword).Scan(&taken)
			if err != nil {
				return 0, err
			}
			if taken {
				skipped++
				continue
			}
		}
		changed = true
		id := old.ID
		if id == "" {
			id = rand.Text()
			_, err = tx.ExecContext(ctx, `INSERT INTO shortcuts(id,provider,keyword,name,url,category,aliases,tags,source,source_key)
 VALUES ($1,'go',$2,$3,$4,$5,'[]','[]',$6,$7)`, id, item.Keyword, item.Name, item.URL, item.Category, source, k)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE shortcuts SET keyword=$2,name=$3,url=$4,category=$5,stale=FALSE WHERE id=$1`,
				id, item.Keyword, item.Name, item.URL, item.Category)
		}
		if err != nil {
			return 0, err
		}
		if claim {
			if _, err := tx.ExecContext(ctx, `INSERT INTO keywords(provider,keyword,scope,shortcut) VALUES('go',$1,'',$2)`, item.Keyword, id); err != nil {
				return 0, err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return 0, err
	}
	if changed {
		s.changed("")
	}
	return skipped, nil
}

func discoverySnapshot(items []DiscoveredShortcut) map[string]Shortcut {
	// Reject both claimants on ambiguity, regardless of discovery order.
	keys, keywords := map[string]int{}, map[string]int{}
	for _, d := range items {
		keys[d.Key]++
		keywords[key(d.Shortcut.Keyword)]++
	}
	wanted := make(map[string]Shortcut)
	for _, d := range items {
		input := d.Shortcut
		item := Shortcut{Provider: "go", Keyword: input.Keyword, Name: input.Name, URL: input.URL, Category: input.Category}
		if strings.TrimSpace(d.Key) == "" || !clean(d.Key, 1024) || keys[d.Key] != 1 ||
			item.validate() != nil || keywords[item.Keyword] != 1 || parameter.MatchString(item.URL) {
			continue
		}
		wanted[d.Key] = item
	}
	return wanted
}

func storedDiscovery(ctx context.Context, tx *sql.Tx, source string) (map[string]Shortcut, error) {
	rows, err := tx.QueryContext(ctx, `SELECT source_key,id,keyword,name,url,category,stale FROM shortcuts WHERE source=$1`, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := make(map[string]Shortcut)
	for rows.Next() {
		var k string
		var item Shortcut
		if err := rows.Scan(&k, &item.ID, &item.Keyword, &item.Name, &item.URL, &item.Category, &item.Stale); err != nil {
			return nil, err
		}
		current[k] = item
	}
	return current, rows.Err()
}
