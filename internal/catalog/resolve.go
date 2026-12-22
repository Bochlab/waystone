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
	result := Resolution{Suggestions: []Shortcut{}}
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
	const lookup = `SELECT p.id,p.template,COALESCE(s.id,''),COALESCE(s.url,'')`
	const from = `
 FROM providers p
 LEFT JOIN keywords k ON k.provider=p.key AND k.keyword=$2 AND k.scope IN ('',$3)
 LEFT JOIN shortcuts s ON s.id=k.shortcut AND NOT s.stale AND (s.owner IS NULL OR s.owner=$3)
 WHERE p.key=$1 AND p.enabled
 ORDER BY s.id IS NULL,k.scope DESC LIMIT 1`
	var err error
	if navigate || user.ID == "" {
		err = s.DB.Read.QueryRowContext(ctx, lookup+from, provider, keyword, user.ID).Scan(&providerID, &template, &id, &target)
	} else {
		const details = `,COALESCE(s.name,''),COALESCE(s.keyword,''),s.owner IS NOT NULL,COALESCE(s.source,'')`
		var m Match
		err = s.DB.Read.QueryRowContext(ctx, lookup+details+from, provider, keyword, user.ID).
			Scan(&providerID, &template, &id, &target, &m.Name, &m.Keyword, &m.Personal, &m.Source)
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
		s.count(visit{providerID, id})
	}
	return result, nil
}

func (s Store) suggestions(ctx context.Context, user auth.User, provider, q, matchID string, size int) ([]Shortcut, error) {
	threshold := max(2, len(q)/3)
	// Skip impossible edit distances before sorting and decoding full rows.
	// Rank an incomplete exact match first. Its alias can still be used
	// when a personal entry shadows the canonical keyword.
	rows, err := s.DB.Read.QueryContext(ctx, "SELECT "+shortcutColumns+` FROM shortcuts s
 WHERE s.provider=$2 AND NOT s.stale
 AND (s.aliases<>'[]' OR length(s.keyword) BETWEEN $3 AND $4 OR substr(s.keyword,1,length($5))=$5)
 AND (s.owner=$1 OR (s.owner IS NULL AND (s.id=$6 OR s.keyword NOT IN (
   SELECT keyword FROM keywords WHERE provider=$2 AND scope=$1))))
 ORDER BY s.id=$6 DESC,s.uses DESC,s.keyword,s.owner IS NULL,s.id`, user.ID, provider, len(q)-threshold, len(q)+threshold, q, matchID)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	type candidate struct {
		item     Shortcut
		distance int
	}
	ranked := make([]candidate, 0, size+1)
	for rows.Next() {
		item, err := scanShortcut(rows)
		if err != nil {
			return nil, err
		}
		score := 65
		for _, k := range append([]string{item.Keyword}, item.Aliases...) {
			if strings.HasPrefix(k, q) {
				score = 0
				break
			}
			score = min(score, distance(q, k))
		}
		if score > threshold {
			continue
		}
		// Rows arrive in tie-break order. Keep only the closest matches.
		pos := len(ranked)
		for pos > 0 && ranked[pos-1].distance > score {
			pos--
		}
		if pos < size {
			ranked = slices.Insert(ranked, pos, candidate{item, score})
			ranked = ranked[:min(size, len(ranked))]
		}
		if len(ranked) == size && ranked[size-1].distance == 0 {
			break
		}
	}
	out := []Shortcut{}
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
