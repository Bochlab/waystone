package catalog

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"log/slog"
	"strings"

	"github.com/bochlab/waystone/internal/auth"
	"go.yaml.in/yaml/v3"
)

const MaxImportBytes = 1 << 20

type Export struct {
	Version   int        `json:"version"`
	Providers []Provider `json:"providers"`
	Shortcuts []Shortcut `json:"shortcuts"`
}

type Counts struct {
	Providers int `json:"providers"`
	Shortcuts int `json:"shortcuts"`
}

func (s Store) Export(ctx context.Context, user auth.User) (Export, error) {
	result := Export{Version: 1, Providers: []Provider{}, Shortcuts: []Shortcut{}}
	// A concurrent rename must not split providers and shortcuts across revisions.
	tx, err := s.DB.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return result, err
	}
	defer tx.Rollback()
	if user.Admin {
		result.Providers, err = providers(ctx, tx)
		if err != nil {
			return result, err
		}
		for i := range result.Providers {
			result.Providers[i].ID = ""
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+shortcutColumns+` FROM shortcuts s
 WHERE s.source='' AND (s.owner=$1 OR (s.owner IS NULL AND $2))`+shortcutOrder, user.ID, user.Admin)
	if err != nil {
		return result, err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return result, err
		}
		item.ID = ""
		result.Shortcuts = append(result.Shortcuts, item)
	}
	return result, rows.Err()
}

func decodeExport(data string, payload *Export) bool {
	// A YAML flow mapping can also start with '{'. Detect JSON by its syntax.
	if raw := jsontext.Value(data); raw.IsValid() {
		return json.Unmarshal(raw, payload, json.RejectUnknownMembers(true)) == nil
	}
	decoder := yaml.NewDecoder(strings.NewReader(data))
	decoder.KnownFields(true)
	return decoder.Decode(payload) == nil && decoder.Decode(new(any)) == io.EOF
}

func (s Store) Import(ctx context.Context, user auth.User, data string) (Counts, error) {
	var payload Export
	var counts Counts
	if len(data) > MaxImportBytes {
		return counts, &Problem{413, "Split the import into requests of at most 1 MiB each."}
	}
	if !decodeExport(data, &payload) || payload.Version != 1 {
		return counts, invalid("Expected one Waystone JSON or YAML export with version 1.")
	}
	if !user.Admin && len(payload.Providers) > 0 {
		return counts, forbidden
	}
	if len(payload.Providers)+len(payload.Shortcuts) > 10000 {
		return counts, invalid("Import up to 10,000 entries at a time.")
	}
	seen := make(map[string]bool, len(payload.Providers))
	for _, p := range payload.Providers {
		k := key(p.Key)
		if seen[k] {
			return counts, &Problem{409, "Each provider key may appear only once in the import."}
		}
		seen[k] = true
	}
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		for _, p := range payload.Providers {
			id := ""
			if key(p.Key) == "go" {
				var original bool
				err := tx.QueryRowContext(ctx, "SELECT name='Waystone' AND template='' AND enabled AND uses=0 FROM providers WHERE id='go'").Scan(&original)
				if err != nil {
					return err
				}
				if !original {
					var same bool
					err = tx.QueryRowContext(ctx, "SELECT name=$1 AND template=$2 AND enabled=$3 FROM providers WHERE id='go'", p.Name, p.Template, p.Enabled).Scan(&same)
					if err != nil {
						return err
					}
					if !same {
						return &Problem{409, "The default provider has been customized. Merge it manually."}
					}
					continue
				}
				id = "go"
			}
			if err := saveProvider(ctx, tx, id, &p); err != nil {
				return err
			}
			counts.Providers++
		}
		for _, item := range payload.Shortcuts {
			if err := saveShortcut(ctx, tx, user, "", &item); err != nil {
				return err
			}
			counts.Shortcuts++
		}
		return nil
	})
	if err == nil && user.Admin {
		slog.Info("catalog changed", "action", "import", "actor", user.ID, "providers", counts.Providers, "shortcuts", counts.Shortcuts)
	}
	return counts, err
}
