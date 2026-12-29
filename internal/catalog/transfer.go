package catalog

import (
	"context"
	"database/sql"
	"encoding/json/jsontext"
	"encoding/json/v2"
	"io"
	"log/slog"
	"strconv"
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

type ExportOptions struct {
	Format       string
	Version      int
	Parts        bool
	PersonalOnly bool
}

// WriteExport emits a single file in chunks, or one JSON string per
// importable file. The callback must consume the bytes before returning.
func (s Store) WriteExport(ctx context.Context, user auth.User, options ExportOptions, emit func([]byte) error) error {
	if options.Version != 1 && options.Version != 2 {
		return invalid("Choose export version 1 or 2.")
	}
	files := exportWriter{format: options.Format, version: options.Version, parts: options.Parts, emit: emit}
	if err := s.export(ctx, user.ID, user.Admin && !options.PersonalOnly, &files); err != nil {
		return err
	}
	return files.finish()
}

func (s Store) export(ctx context.Context, account string, includeShared bool, files *exportWriter) error {
	// A concurrent rename must not split providers and shortcuts across revisions.
	tx, err := s.DB.Read.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if includeShared {
		err = eachProvider(ctx, tx, func(p Provider) error {
			// Keep the existing file shape without exporting activity.
			p.ID, p.EditVersion, p.Uses = "", nil, 0
			if files.version == 1 {
				p.Icon = nil
			}
			return files.add(p)
		})
		if err != nil {
			return err
		}
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+shortcutColumns+` FROM shortcuts s
 WHERE s.source='' AND (s.owner=$1 OR (s.owner IS NULL AND $2))`+shortcutOrder, account, includeShared)
	if err != nil {
		return err
	}
	defer rows.Close()
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return err
		}
		item.ID, item.EditVersion, item.Uses = "", nil, 0
		if files.version == 1 {
			item.Icon = nil
		}
		if err := files.add(item); err != nil {
			return err
		}
	}
	return rows.Err()
}

// Providers precede shortcuts in every snapshot. Encode one record at a time
// so neither a single download nor a split file needs the whole directory.
type exportWriter struct {
	version        int
	format         string
	parts          bool
	emit           func([]byte) error
	buf, quoted    []byte
	count, encoded int
	shortcuts      bool
}

func (w *exportWriter) add(item any) error {
	var raw []byte
	var err error
	if w.format == "yaml" {
		raw, err = yaml.Marshal([]any{item})
	} else {
		raw, err = json.Marshal(item)
	}
	if err != nil {
		return err
	}
	if w.parts {
		w.quoted, err = jsontext.AppendQuote(w.quoted[:0], raw)
		if err != nil {
			return err
		}
		// Reserve space for both empty lists, version and the {"data":...}
		// wrapper. Each entry needs at most one comma in addition to its text.
		n := len(w.quoted) - 2 + 1
		const budget = MaxImportBytes - 64
		if n > budget {
			return invalid("An entry exceeds the import limit.")
		}
		if w.count >= maxImportEntries || w.encoded+n > budget {
			if err := w.finish(); err != nil {
				return err
			}
		}
		w.encoded += n
	}
	if w.count == 0 {
		w.start()
	}
	if _, shortcut := item.(Shortcut); shortcut && !w.shortcuts {
		w.nextList()
	} else if w.count > 0 && w.format != "yaml" {
		w.buf = append(w.buf, ',')
	}
	w.buf = append(w.buf, raw...)
	w.count++
	if !w.parts && len(w.buf) >= 64<<10 {
		err = w.emit(w.buf)
		w.buf = w.buf[:0]
	}
	return err
}

func (w *exportWriter) start() {
	version := strconv.Itoa(w.version)
	if w.format == "yaml" {
		w.buf = append(w.buf, "version: "+version+"\nproviders:\n"...)
	} else {
		w.buf = append(w.buf, `{"version":`+version+`,"providers":[`...)
	}
}

func (w *exportWriter) nextList() {
	w.shortcuts = true
	if w.format == "yaml" {
		if w.count == 0 {
			w.buf = append(w.buf, "  []\n"...)
		}
		w.buf = append(w.buf, "shortcuts:\n"...)
	} else {
		w.buf = append(w.buf, `],"shortcuts":[`...)
	}
}

func (w *exportWriter) finish() error {
	if w.count == 0 {
		w.start()
	}
	if !w.shortcuts {
		w.nextList()
		if w.format == "yaml" {
			w.buf = append(w.buf, "  []\n"...)
		}
	}
	if w.format != "yaml" {
		w.buf = append(w.buf, ']', '}')
	}
	if !w.parts {
		return w.emit(w.buf)
	}
	var err error
	w.quoted, err = jsontext.AppendQuote(w.quoted[:0], w.buf)
	if err != nil {
		return err
	}
	w.buf = w.buf[:0]
	w.count, w.encoded, w.shortcuts = 0, 0, false
	return w.emit(w.quoted)
}

func decodeExport(data string, payload any) bool {
	// A YAML flow mapping can also start with '{'. Detect JSON by its syntax.
	if raw := jsontext.Value(data); raw.IsValid() {
		return json.Unmarshal(raw, payload, json.RejectUnknownMembers(true)) == nil
	}
	// The decoder compares every pair of keys in a mapping and keeps one error
	// per duplicate, so check the plain syntax tree first.
	var tree, extra yaml.Node
	syntax := yaml.NewDecoder(strings.NewReader(data))
	if syntax.Decode(&tree) != nil || syntax.Decode(&extra) != io.EOF || !plainMappings(&tree) {
		return false
	}
	decoder := yaml.NewDecoder(strings.NewReader(data))
	decoder.KnownFields(true)
	return decoder.Decode(payload) == nil
}

// plainMappings rejects duplicate keys and mappings larger than any known entry.
func plainMappings(n *yaml.Node) bool {
	if n.Kind == yaml.MappingNode {
		const maxKeys = 32
		if len(n.Content) > 2*maxKeys {
			return false
		}
		seen := make(map[string]bool, len(n.Content)/2)
		for i := 0; i < len(n.Content); i += 2 {
			if seen[n.Content[i].Value] {
				return false
			}
			seen[n.Content[i].Value] = true
		}
	}
	for _, child := range n.Content {
		if !plainMappings(child) {
			return false
		}
	}
	return true
}

func readImport(user auth.User, data string) (Export, error) {
	var payload Export
	if len(data) > MaxImportBytes {
		return payload, &Problem{413, "Split the import into requests of at most 1 MiB each."}
	}
	if !decodeExport(data, &payload) || (payload.Version != 1 && payload.Version != 2) {
		return payload, invalid("Expected one Waystone JSON or YAML export with version 1 or 2.")
	}
	if !user.Admin && len(payload.Providers) > 0 {
		return payload, forbidden
	}
	if len(payload.Providers)+len(payload.Shortcuts) > maxImportEntries {
		return payload, invalid("Import up to 10,000 entries at a time.")
	}
	// Pointers alone cannot distinguish a missing field from an explicit null.
	var fields struct {
		Version   int              `json:"version"`
		Providers []map[string]any `json:"providers"`
		Shortcuts []map[string]any `json:"shortcuts"`
	}
	if !decodeExport(data, &fields) {
		return payload, invalid("Invalid directory file.")
	}
	for _, item := range append(fields.Providers, fields.Shortcuts...) {
		if _, present := item["editVersion"]; present {
			return payload, invalid("Omit editVersion from directory files.")
		}
		if _, present := item["icon"]; present && payload.Version == 1 {
			return payload, invalid("Icon fields require version 2.")
		}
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
	if user.TokenReadOnly {
		return Counts{}, readOnly
	}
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
				reuse, err := s.reuseDefault(ctx, tx, &p, payload.Version)
				if err != nil {
					return err
				}
				if reuse {
					continue
				}
				id = "go"
			}
			if err := s.saveProvider(ctx, tx, id, &p); err != nil {
				return err
			}
			counts.Providers++
		}
		known := map[string]bool{}
		for _, item := range payload.Shortcuts {
			if err := saveShortcut(ctx, tx, user, "", &item, known); err != nil {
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

func (s Store) reuseDefault(ctx context.Context, tx *sql.Tx, p *Provider, version int) (bool, error) {
	var original, same bool
	err := tx.QueryRowContext(ctx, `SELECT name='Waystone' AND template='' AND enabled AND icon='' AND NOT import_locked AND uses=0,
 name=$1 AND template=$2 AND enabled=$3 AND ($4 OR icon=COALESCE($5,'')),edit_version FROM providers WHERE id='go'`,
		p.Name, p.Template, p.Enabled, version == 1, p.Icon).Scan(&original, &same, &p.EditVersion)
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
			reuse, err := s.reuseDefault(ctx, tx, &p, payload.Version)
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
	// Read every keyword at once. One query per entry took seconds with PostgreSQL.
	taken, err := takenKeywords(ctx, tx, user.ID)
	if err != nil {
		return counts, err
	}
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
			if taken[c] {
				return counts, &Problem{409, "Keyword or alias already taken: " + item.Provider + "/" + k}
			}
			taken[c] = true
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

type claim struct{ provider, keyword, scope string }

func takenKeywords(ctx context.Context, tx *sql.Tx, account string) (map[claim]bool, error) {
	rows, err := tx.QueryContext(ctx, "SELECT provider,keyword,scope FROM keywords WHERE scope IN ('',$1)", account)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	taken := make(map[claim]bool)
	for rows.Next() {
		var c claim
		if err := rows.Scan(&c.provider, &c.keyword, &c.scope); err != nil {
			return nil, err
		}
		taken[c] = true
	}
	return taken, rows.Err()
}
