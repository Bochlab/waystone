package catalog

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"unicode"

	"github.com/bochlab/waystone/internal/auth"
)

func (s Store) Resolve(ctx context.Context, user auth.User, provider, input string, navigate bool) (Resolution, error) {
	if navigate && user.TokenReadOnly {
		return Resolution{}, readOnly
	}
	return s.resolve(ctx, user, provider, input, navigate, 5)
}

// Preview lets the results page request more than the usual five suggestions.
func (s Store) Preview(ctx context.Context, user auth.User, provider, input string, limit *int) (Resolution, error) {
	if limit == nil {
		return s.Resolve(ctx, user, provider, input, false)
	}
	if *limit < 1 || *limit > 50 {
		return Resolution{}, invalid("Use a suggestion limit of 1–50.")
	}
	return s.resolve(ctx, user, provider, input, false, *limit)
}

func (s Store) resolve(ctx context.Context, user auth.User, provider, input string, navigate bool, limit int) (Resolution, error) {
	result := Resolution{Suggestions: []Suggestion{}}
	provider = key(provider)
	input = strings.TrimSpace(input)
	if !keyPattern.MatchString(provider) || !clean(input, 4096) {
		return result, invalid("Invalid provider or query. Use at most 4096 bytes of plain text.")
	}
	keyword, args := input, ""
	if i := strings.IndexFunc(input, unicode.IsSpace); i >= 0 {
		keyword, args = input[:i], strings.TrimSpace(input[i:])
	}
	keyword = key(keyword)
	// Read the fallback and effective shortcut in one snapshot. A rename must
	// never turn a saved keyword into an external search.
	var providerID, template, id, target string
	var personal bool
	const lookup = `SELECT p.id,p.template,COALESCE(s.id,''),COALESCE(s.url,''),s.owner IS NOT NULL`
	const from = `
 FROM providers p
 LEFT JOIN keywords k ON k.provider=p.key AND k.keyword=$2 AND k.scope IN ('',$3)
 LEFT JOIN shortcuts s ON s.id=k.shortcut AND NOT s.stale AND (s.owner IS NULL OR s.owner=$3)
 WHERE p.key=$1 AND p.enabled
 ORDER BY s.id IS NULL,k.scope DESC LIMIT 1`
	var err error
	if navigate || user.ID == "" {
		err = s.DB.Read.QueryRowContext(ctx, lookup+from, provider, keyword, user.ID).Scan(&providerID, &template, &id, &target, &personal)
	} else {
		const details = `,COALESCE(s.name,''),COALESCE(s.keyword,''),COALESCE(s.source,'')`
		var m Match
		err = s.DB.Read.QueryRowContext(ctx, lookup+details+from, provider, keyword, user.ID).
			Scan(&providerID, &template, &id, &target, &m.Personal, &m.Name, &m.Keyword, &m.Source)
		if id != "" {
			if keyword != m.Keyword {
				m.Alias = keyword
			}
			result.Match = &m
		}
	}
	if errors.Is(err, sql.ErrNoRows) {
		result.Message = "This provider is unavailable."
		return result, nil
	}
	if err != nil {
		return result, err
	}
	switch {
	case id != "":
		result.URL, result.Message = expand(target, args)
	case input == "":
		result.Message = "Enter a keyword to continue."
	case template != "":
		result.URL, result.Message = expand(template, input)
		result.Fallback = !navigate && user.ID != "" && result.URL != ""
	default:
		result.Message = "No matching shortcut."
		if !navigate && user.ID != "" && keyPattern.MatchString(keyword) {
			result.MissingKeyword = keyword
		}
	}
	if result.URL == "" {
		// The browser fetches suggestions through /api/resolve after loading a miss.
		if !navigate && user.ID != "" && len(keyword) <= 64 {
			result.Suggestions, err = s.suggestions(ctx, user, provider, keyword, id, limit)
			return result, err
		}
		return result, nil
	}
	if navigate {
		s.count(visit{providerID, id, personal})
	}
	return result, nil
}

func personalKeywords(ctx context.Context, tx *sql.Tx, account, provider string) (map[string]bool, error) {
	rows, err := tx.QueryContext(ctx, `SELECT keyword FROM keywords WHERE shortcut IN (
 SELECT id FROM shortcuts WHERE owner=$1 AND provider=$2)`, account, provider)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	words := make(map[string]bool)
	for rows.Next() {
		var word string
		if err := rows.Scan(&word); err != nil {
			return nil, err
		}
		words[word] = true
	}
	return words, rows.Err()
}

// A personal command shadows only that spelling, so a different alias of
// the same shared shortcut may still be the best correction.
func (s Shortcut) closestKeyword(q string, shadowed map[string]bool) (string, int) {
	best, score := "", 65
	for _, k := range append([]string{s.Keyword}, s.Aliases...) {
		if !s.Personal && shadowed[k] {
			continue
		}
		if k == q {
			return k, 0
		}
		d := 0
		if !strings.HasPrefix(k, q) {
			d = distance(q, k)
		}
		if d < score {
			best, score = k, d
		}
	}
	return best, score
}

func (s Store) suggestions(ctx context.Context, user auth.User, provider, q, matchID string, size int) ([]Suggestion, error) {
	threshold := max(2, len(q)/3)
	// Read personal overrides and candidate shortcuts from one snapshot.
	tx, err := s.DB.Read.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead, ReadOnly: true})
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	shadowed, err := personalKeywords(ctx, tx, user.ID, provider)
	if err != nil {
		return nil, err
	}
	rows, err := tx.QueryContext(ctx, "SELECT "+shortcutColumns+` FROM shortcuts s
 WHERE s.provider=$2 AND NOT s.stale AND (s.owner IS NULL OR s.owner=$1)
 AND (s.aliases<>'[]' OR length(s.keyword) BETWEEN $3 AND $4 OR substr(s.keyword,1,length($5))=$5)
 ORDER BY s.id=$6 DESC,s.uses DESC,s.keyword,s.owner IS NULL,s.id`, user.ID, provider, len(q)-threshold, len(q)+threshold, q, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type candidate struct {
		item     Suggestion
		distance int
	}
	ranked := make([]candidate, 0, size+1)
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return nil, err
		}
		best, score := item.closestKeyword(q, shadowed)
		if score > threshold {
			continue
		}
		// Rows arrive in tie-break order. Keep only the closest matches.
		pos := len(ranked)
		for pos > 0 && ranked[pos-1].distance > score {
			pos--
		}
		if pos < size {
			suggestion := Suggestion{Shortcut: item}
			if best != item.Keyword {
				suggestion.Alias = best
			}
			ranked = slices.Insert(ranked, pos, candidate{suggestion, score})
			ranked = ranked[:min(size, len(ranked))]
		}
		if len(ranked) == size && ranked[size-1].distance == 0 {
			break
		}
	}
	out := []Suggestion{}
	for _, c := range ranked {
		out = append(out, c.item)
	}
	return out, rows.Err()
}

// Levenshtein distance for the bounded ASCII keyword space.
func distance(a, b string) int {
	var row [65]int
	for i := 0; i <= len(b); i++ {
		row[i] = i
	}
	for i := 0; i < len(a); i++ {
		diagonal := row[0]
		row[0]++
		for j := 1; j <= len(b); j++ {
			cost := 1
			if a[i] == b[j-1] {
				cost = 0
			}
			row[j], diagonal = min(row[j]+1, row[j-1]+1, diagonal+cost), row[j]
		}
	}
	return row[len(b)]
}
