package catalog

import (
	"context"
	"crypto/rand"
	"database/sql"
	"errors"
	"regexp"
	"strings"

	"github.com/jackc/pgx/v5/pgconn"
)

// DiscoveredShortcut identifies a resource by a stable key within its source.
type DiscoveredShortcut struct {
	Key        string
	Identifier string // Container or route name, never a Compose label.
	Shortcut   Shortcut
}

type SkippedEntry struct {
	Identifier string `json:"identifier"`
	Reason     string `json:"reason"`
}

type DiscoveryReport struct {
	Skipped int            `json:"skipped"`
	Details []SkippedEntry `json:"details,omitempty"`
}

var resourceName = regexp.MustCompile(`^[a-zA-Z0-9][a-zA-Z0-9._-]*(/[a-zA-Z0-9][a-zA-Z0-9._-]*){0,2}$`)

func (r *DiscoveryReport) skip(identifier, reason string) {
	r.Skipped++
	if len(r.Details) == 20 {
		return
	}
	// Leave room for a route's kind, namespace and full resource name.
	if len(identifier) > 512 || !resourceName.MatchString(identifier) {
		identifier = "Unknown resource"
	}
	r.Details = append(r.Details, SkippedEntry{identifier, reason})
}

func (s Store) DiscoveredCount(ctx context.Context, source string) (int, error) {
	var count int
	err := s.DB.Read.QueryRowContext(ctx, "SELECT COUNT(*) FROM shortcuts WHERE source=$1 AND NOT stale", source).Scan(&count)
	return count, err
}

// SyncDiscovered applies one complete, successful snapshot. An empty snapshot
// retires the source's links. A failed fetch must not call this method.
func (s Store) SyncDiscovered(ctx context.Context, source string, items []DiscoveredShortcut) (DiscoveryReport, error) {
	if source != "docker" && source != "kubernetes" {
		return DiscoveryReport{}, invalid("Unknown discovery source.")
	}
	wanted, rejected := discoverySnapshot(items)
	// A visit can change a row after the PostgreSQL snapshot starts.
	for attempt := 1; ; attempt++ {
		report := rejected
		err := s.applyDiscovery(ctx, source, wanted, &report)
		if pg, ok := errors.AsType[*pgconn.PgError](err); !ok || pg.Code != "40001" || attempt == 3 || ctx.Err() != nil {
			return report, err
		}
	}
}

func (s Store) applyDiscovery(ctx context.Context, source string, wanted map[string]DiscoveredShortcut, report *DiscoveryReport) error {
	// A concurrent change must not split the shortcut and keyword mappings.
	tx, err := s.DB.Write.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	current, err := storedDiscovery(ctx, tx, source)
	if err != nil {
		return err
	}
	changed := false
	// Release old keywords first so two resources can exchange names.
	for k, old := range current {
		if old.Stale || old.Keyword == wanted[k].Shortcut.Keyword {
			continue
		}
		changed = true
		if _, err := tx.ExecContext(ctx, "UPDATE shortcuts SET stale=TRUE WHERE id=$1", old.ID); err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, "DELETE FROM keywords WHERE shortcut=$1", old.ID); err != nil {
			return err
		}
	}
	for k, candidate := range wanted {
		item := candidate.Shortcut
		old := current[k]
		claim := old.Stale || old.Keyword != item.Keyword
		if !claim && old.Name == item.Name && old.URL == item.URL && old.Category == item.Category && sameIcon(old.Icon, item.Icon) {
			continue
		}
		if claim {
			var alias bool
			err := tx.QueryRowContext(ctx, `SELECT s.keyword<>k.keyword FROM keywords k JOIN shortcuts s ON s.id=k.shortcut
 WHERE k.provider='go' AND k.scope='' AND k.keyword=$1`, item.Keyword).Scan(&alias)
			if err == nil {
				reason := "Conflicts with a shared keyword"
				if alias {
					reason = "Conflicts with a shared alias"
				}
				report.skip(candidate.Identifier, reason)
				continue
			}
			if !errors.Is(err, sql.ErrNoRows) {
				return err
			}
		}
		changed = true
		id := old.ID
		if id == "" {
			id = rand.Text()
			_, err = tx.ExecContext(ctx, `INSERT INTO shortcuts(id,provider,keyword,name,url,category,aliases,tags,source,source_key,icon)
 VALUES ($1,'go',$2,$3,$4,$5,'[]','[]',$6,$7,COALESCE($8,''))`, id, item.Keyword, item.Name, item.URL, item.Category, source, k, item.Icon)
		} else {
			_, err = tx.ExecContext(ctx, `UPDATE shortcuts SET keyword=$2,name=$3,url=$4,category=$5,icon=COALESCE($6,''),stale=FALSE WHERE id=$1`,
				id, item.Keyword, item.Name, item.URL, item.Category, item.Icon)
		}
		if err != nil {
			return err
		}
		if claim {
			if _, err := tx.ExecContext(ctx, `INSERT INTO keywords(provider,keyword,scope,shortcut) VALUES('go',$1,'',$2)`, item.Keyword, id); err != nil {
				return err
			}
		}
	}
	if err := tx.Commit(); err != nil {
		return err
	}
	if changed {
		s.changed("")
	}
	return nil
}

func sameIcon(a, b *string) bool {
	return a == b || (a != nil && b != nil && *a == *b)
}

func discoverySnapshot(items []DiscoveredShortcut) (map[string]DiscoveredShortcut, DiscoveryReport) {
	var report DiscoveryReport
	// Reject both claimants on ambiguity, regardless of discovery order.
	keys, keywords := map[string]int{}, map[string]int{}
	for _, d := range items {
		keys[d.Key]++
		keywords[key(d.Shortcut.Keyword)]++
	}
	wanted := make(map[string]DiscoveredShortcut)
	for _, d := range items {
		input := d.Shortcut
		item := Shortcut{Provider: "go", Keyword: input.Keyword, Name: input.Name, URL: input.URL, Category: input.Category, Icon: discoveredIcon(input.Icon)}
		err := item.validate()
		switch {
		case strings.TrimSpace(d.Key) == "" || !clean(d.Key, 1024):
			report.skip(d.Identifier, "Invalid resource identity")
		case keys[d.Key] != 1:
			report.skip(d.Identifier, "Duplicate resource with conflicting metadata")
		case !keyPattern.MatchString(item.Keyword):
			report.skip(d.Identifier, "Invalid keyword")
		case keywords[item.Keyword] != 1:
			report.skip(d.Identifier, "Duplicate keyword in this source")
		case parameter.MatchString(item.URL) || (err != nil && validateURL(item.URL) != nil):
			report.skip(d.Identifier, "Missing or invalid destination")
		case err != nil:
			report.skip(d.Identifier, "Invalid name or category")
		default:
			d.Shortcut = item
			wanted[d.Key] = d
		}
	}
	return wanted, report
}

func storedDiscovery(ctx context.Context, tx *sql.Tx, source string) (map[string]Shortcut, error) {
	rows, err := tx.QueryContext(ctx, `SELECT source_key,id,keyword,name,url,category,stale,NULLIF(icon,'') FROM shortcuts WHERE source=$1`, source)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	current := make(map[string]Shortcut)
	for rows.Next() {
		var k string
		var item Shortcut
		if err := rows.Scan(&k, &item.ID, &item.Keyword, &item.Name, &item.URL, &item.Category, &item.Stale, &item.Icon); err != nil {
			return nil, err
		}
		current[k] = item
	}
	return current, rows.Err()
}
