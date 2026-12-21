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
const maxImportEntries = 10000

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
	files := exportWriter{Export: Export{Version: 1, Providers: []Provider{}, Shortcuts: []Shortcut{}}}
	err := s.export(ctx, user, &files)
	return files.Export, err
}

// ExportParts streams quoted version 1 files from one snapshot, providers first.
// The callback must consume the bytes before returning.
func (s Store) ExportParts(ctx context.Context, user auth.User, format string, emit func([]byte) error) error {
	files := exportWriter{format: format, emit: emit}
	if err := s.export(ctx, user, &files); err != nil {
		return err
	}
	return files.finish()
}

func (s Store) export(ctx context.Context, user auth.User, files *exportWriter) error {
	// A concurrent rename must not split providers and shortcuts across revisions.
	tx, err := s.DB.Read.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if user.Admin {
		err = eachProvider(ctx, tx, func(p Provider) error {
			p.ID = ""
			return files.provider(p)
		})
		if err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+shortcutColumns+` FROM shortcuts s
 WHERE s.source='' AND (s.owner=$1 OR (s.owner IS NULL AND $2))`+shortcutOrder, user.ID, user.Admin)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return err
		}
		item.ID = ""
		if err := files.shortcut(item); err != nil {
			return err
		}
	}
	return rows.Err()
}

type exportWriter struct {
	Export
	format     string
	emit       func([]byte) error
	size       int
	entrySizes []int
	quoted     []byte
}

func (w *exportWriter) provider(p Provider) error {
	w.Providers = append(w.Providers, p)
	if w.emit == nil {
		return nil
	}
	return w.add(len(p.Key) + len(p.Name) + len(p.Template))
}

func (w *exportWriter) shortcut(s Shortcut) error {
	w.Shortcuts = append(w.Shortcuts, s)
	if w.emit == nil {
		return nil
	}
	n := len(s.Provider) + len(s.Keyword) + len(s.Name) + len(s.URL) + len(s.Category)
	for _, alias := range s.Aliases {
		n += len(alias)
	}
	for _, tag := range s.Tags {
		n += len(tag)
	}
	return w.add(n)
}

// Bound the unescaped input before encoding. Save any remainder for the
// next file, so escaping a few characters doesn't create tiny extra parts.
func (w *exportWriter) add(n int) error {
	w.size += n
	w.entrySizes = append(w.entrySizes, n)
	for w.size >= MaxImportBytes || len(w.entrySizes) >= maxImportEntries {
		if err := w.write(); err != nil {
			return err
		}
	}
	return nil
}

func (w *exportWriter) finish() error {
	// An empty directory still downloads as one file.
	for len(w.entrySizes) > 0 || w.quoted == nil {
		if err := w.write(); err != nil {
			return err
		}
	}
	return nil
}

func (w *exportWriter) write() error {
	limit := len(w.entrySizes)
	for {
		p := min(limit, len(w.Providers))
		part := Export{Version: 1, Providers: w.Providers[:p], Shortcuts: w.Shortcuts[:limit-p]}
		var raw []byte
		var err error
		if w.format == "yaml" {
			raw, err = yaml.Marshal(part)
		} else {
			raw, err = json.Marshal(part)
		}
		if err != nil {
			return err
		}
		w.quoted, err = jsontext.AppendQuote(w.quoted[:0], raw)
		if err != nil {
			return err
		}
		if size := len(w.quoted) + len(`{"data":}`); size > MaxImportBytes {
			if limit <= 1 {
				return invalid("An entry exceeds the import limit.")
			}
			limit = max(1, int(int64(limit)*MaxImportBytes/int64(size)))
			continue
		}
		for _, n := range w.entrySizes[:limit] {
			w.size -= n
		}
		w.entrySizes = w.entrySizes[limit:]
		w.Providers, w.Shortcuts = w.Providers[p:], w.Shortcuts[limit-p:]
		return w.emit(w.quoted)
	}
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

func readImport(user auth.User, data string) (Export, error) {
	var payload Export
	if len(data) > MaxImportBytes {
		return payload, &Problem{413, "Split the import into requests of at most 1 MiB each."}
	}
	if !decodeExport(data, &payload) || payload.Version != 1 {
		return payload, invalid("Expected one Waystone JSON or YAML export with version 1.")
	}
	if !user.Admin && len(payload.Providers) > 0 {
		return payload, forbidden
	}
	if len(payload.Providers)+len(payload.Shortcuts) > maxImportEntries {
		return payload, invalid("Import up to 10,000 entries at a time.")
	}
	seen := make(map[string]bool, len(payload.Providers))
	for i := range payload.Providers {
		p := &payload.Providers[i]
		if err := p.validate(); err != nil {
			return payload, err
		}
		if seen[p.Key] {
			return payload, &Problem{409, "Each provider key may appear only once in the import."}
		}
		seen[p.Key] = true
	}
	return payload, nil
}

func (s Store) Import(ctx context.Context, user auth.User, data string) (Counts, error) {
	var counts Counts
	payload, err := readImport(user, data)
	if err != nil {
		return counts, err
	}
	scope := user.ID
	if user.Admin {
		scope = ""
	}
	err = s.transaction(ctx, scope, func(tx *sql.Tx) error {
		for _, p := range payload.Providers {
			id := ""
			if p.Key == "go" {
				reuse, err := s.reuseDefault(ctx, tx, p)
				if err != nil {
					return err
				}
				if reuse {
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

func (s Store) reuseDefault(ctx context.Context, tx *sql.Tx, p Provider) (bool, error) {
	var original, same bool
	err := tx.QueryRowContext(ctx, `SELECT name='Waystone' AND template='' AND enabled AND NOT import_locked AND uses=0,
 name=$1 AND template=$2 AND enabled=$3 FROM providers WHERE id='go'`, p.Name, p.Template, p.Enabled).Scan(&original, &same)
	s.visits.mu.Lock()
	original = original && !s.visits.defaultUsed
	s.visits.mu.Unlock()
	if err == nil && !original && !same {
		return false, &Problem{409, "The default provider is in use or customized. Merge it manually."}
	}
	return !original, err
}

// PreviewImport checks a read-only snapshot. Import still enforces every rule
// in its write transaction, since another editor can commit after the preview.
func (s Store) PreviewImport(ctx context.Context, user auth.User, data string) (Counts, error) {
	payload, err := readImport(user, data)
	counts := Counts{len(payload.Providers), len(payload.Shortcuts)}
	if err != nil {
		return counts, err
	}
	tx, err := s.DB.Read.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return counts, err
	}
	defer tx.Rollback()
	current, err := providers(ctx, tx)
	if err != nil {
		return counts, err
	}
	known := make(map[string]bool, len(current))
	for _, p := range current {
		known[p.Key] = true
	}
	for _, p := range payload.Providers {
		if p.Key == "go" {
			reuse, err := s.reuseDefault(ctx, tx, p)
			if err != nil {
				return counts, err
			}
			if reuse {
				counts.Providers--
			}
		} else if known[p.Key] {
			return counts, &Problem{409, "Provider already exists: " + p.Key}
		}
		known[p.Key] = true
	}
	type claim struct{ provider, keyword, scope string }
	seen := make(map[claim]bool, len(payload.Shortcuts))
	personal := 0
	for _, item := range payload.Shortcuts {
		if err := item.validateManual(user); err != nil {
			return counts, err
		}
		if !known[item.Provider] {
			return counts, invalid("Unknown provider: " + item.Provider)
		}
		scope := ""
		if item.Personal {
			personal++
			scope = user.ID
		}
		for _, k := range append([]string{item.Keyword}, item.Aliases...) {
			c := claim{item.Provider, k, scope}
			var taken bool
			err := tx.QueryRowContext(ctx, "SELECT EXISTS(SELECT 1 FROM keywords WHERE provider=$1 AND keyword=$2 AND scope=$3)", item.Provider, k, scope).Scan(&taken)
			if err != nil {
				return counts, err
			}
			if seen[c] || taken {
				return counts, &Problem{409, "Keyword or alias already taken: " + item.Provider + "/" + k}
			}
			seen[c] = true
		}
	}
	if personal > 0 {
		var used int
		if err := tx.QueryRowContext(ctx, "SELECT count(*) FROM shortcuts WHERE owner=$1", user.ID).Scan(&used); err != nil {
			return counts, err
		}
		if used+personal > personalLimit {
			return counts, quotaExceeded
		}
	}
	return counts, nil
}
