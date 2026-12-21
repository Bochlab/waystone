package catalog

import (
	"context"
	"database/sql"
	"io"
	"strings"

	"github.com/bochlab/waystone/internal/auth"
	"go.yaml.in/yaml/v3"
)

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
	err := s.transaction(ctx, func(tx *sql.Tx) error {
		if user.Admin {
			ps, err := providers(ctx, tx)
			if err != nil {
				return err
			}
			for _, p := range ps {
				p.ID = ""
				result.Providers = append(result.Providers, p)
			}
		}
		items, err := shortcuts(ctx, tx, user, "", "")
		if err != nil {
			return err
		}
		for _, item := range items {
			if user.Admin || item.Personal {
				item.ID = ""
				result.Shortcuts = append(result.Shortcuts, item)
			}
		}
		return nil
	})
	return result, err
}

func (s Store) Import(ctx context.Context, user auth.User, data string) (Counts, error) {
	var payload Export
	var counts Counts
	decoder := yaml.NewDecoder(strings.NewReader(data))
	decoder.KnownFields(true)
	if decoder.Decode(&payload) != nil || decoder.Decode(new(any)) != io.EOF || payload.Version != 1 {
		return counts, invalid("Expected one Waystone JSON or YAML export with version 1.")
	}
	if !user.Admin && len(payload.Providers) > 0 {
		return counts, forbidden
	}
	if len(payload.Providers)+len(payload.Shortcuts) > 10000 {
		return counts, invalid("Import up to 10,000 entries at a time.")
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
	return counts, err
}
