// Package catalog implements the shared rules for HTTP, MCP and imports.
package catalog

import (
	_ "embed"
	"encoding/json"
	"fmt"
	"net/url"
	"regexp"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"
)

type Provider struct {
	EditVersion *int64  `json:"editVersion,omitempty" yaml:"-"`
	ID          string  `json:"id,omitempty"`
	Key         string  `json:"key"`
	Name        string  `json:"name"`
	Icon        *string `json:"icon,omitempty" yaml:"icon,omitempty"`
	Template    string  `json:"template"`
	Enabled     bool    `json:"enabled"`
	Uses        int64   `json:"uses"`
}

type Shortcut struct {
	EditVersion *int64   `json:"editVersion,omitempty" yaml:"-"`
	ID          string   `json:"id,omitempty"`
	Provider    string   `json:"provider"`
	Keyword     string   `json:"keyword"`
	Name        string   `json:"name"`
	Icon        *string  `json:"icon,omitempty" yaml:"icon,omitempty"`
	URL         string   `json:"url"`
	Aliases     []string `json:"aliases"`
	Category    string   `json:"category"`
	Tags        []string `json:"tags"`
	Personal    bool     `json:"personal"`
	Favorite    bool     `json:"favorite"`
	Uses        int64    `json:"uses"`
	Source      string   `json:"source,omitempty" yaml:"-"`
	Stale       bool     `json:"stale,omitzero" yaml:"-"`
}

type Match struct {
	Name     string `json:"name"`
	Keyword  string `json:"keyword"`
	Alias    string `json:"alias,omitempty"`
	Personal bool   `json:"personal"`
	Source   string `json:"source,omitempty"`
}

type Suggestion struct {
	Shortcut
	Alias string `json:"alias,omitempty"`
}

type Resolution struct {
	Match          *Match       `json:"match,omitempty"`
	Fallback       bool         `json:"fallback,omitempty"`
	URL            string       `json:"url"`
	Suggestions    []Suggestion `json:"suggestions"`
	Message        string       `json:"message"`
	MissingKeyword string       `json:"missingKeyword,omitempty"`
}

// Problem is safe to return to a client. Database errors are kept internal.
type Problem struct {
	Status  int
	Message string
}

func (p *Problem) Error() string   { return p.Message }
func invalid(message string) error { return &Problem{400, message} }

var (
	readOnly   = &Problem{403, "This API token is read-only."}
	forbidden  = &Problem{403, "Administrator access required."}
	missing    = &Problem{404, "Entry not found."}
	keyPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9._-]{0,63}$`)
	parameter  = regexp.MustCompile(`\{([q1-9])\}`)
)

func key(s string) string { return strings.ToLower(strings.TrimSpace(s)) }
func clean(s string, max int) bool {
	return len(s) <= max && utf8.ValidString(s) && !strings.ContainsFunc(s, unicode.IsControl)
}

//go:embed icons.json
var iconCatalog []byte

type Icon struct {
	Name    string   `json:"name"`
	Aliases []string `json:"aliases,omitempty"`
}

var (
	icons     map[string]Icon
	iconNames = map[string]string{} // Normalized IDs, names and aliases of application logos.
)

// Icons lists only bundled identifiers, never users' assignments.
func Icons() map[string]Icon { return icons }

func init() {
	if err := json.Unmarshal(iconCatalog, &icons); err != nil {
		panic(err)
	}
	for id, icon := range icons {
		if strings.HasPrefix(id, "generic-") {
			continue
		}
		for _, name := range append([]string{id, icon.Name}, icon.Aliases...) {
			iconNames[normalizeIcon(name)] = id
		}
	}
}

// Match web/src/icons.ts.
func normalizeIcon(name string) string { return strings.ToLower(iconSeparators.Replace(name)) }

// Building this once instead of per name saves 5 ms on every start. The container
// health check starts Waystone every 30 seconds.
var iconSeparators = strings.NewReplacer(" ", "", "_", "", "-", "")

// discoveredIcon maps a Waystone ID or a Homepage icon such as "grafana.png" or
// "sh-octelium.svg" to a bundled icon. Anything else uses automatic matching.
func discoveredIcon(hint *string) *string {
	if hint == nil {
		return nil
	}
	id := strings.TrimSpace(*hint)
	if _, ok := icons[id]; ok {
		return &id
	}
	id = strings.TrimPrefix(strings.ToLower(id), "sh-")
	for _, ext := range []string{".svg", ".png", ".webp"} {
		id = strings.TrimSuffix(id, ext)
	}
	if known, ok := iconNames[normalizeIcon(id)]; ok {
		return &known
	}
	return nil
}

// Omission preserves an existing selection. An empty string resets it.
func validateIcon(icon *string) error {
	if icon != nil && *icon != "" {
		if _, ok := icons[*icon]; !ok {
			return invalid("Unknown icon identifier.")
		}
	}
	return nil
}

func (p *Provider) validate() error {
	if err := validateIcon(p.Icon); err != nil {
		return err
	}
	p.Key = key(p.Key)
	p.Name = strings.TrimSpace(p.Name)
	p.Template = strings.TrimSpace(p.Template)
	if !keyPattern.MatchString(p.Key) {
		return invalid("Invalid provider key. Use up to 64 letters, digits, dots, underscores or hyphens, starting with a letter or digit.")
	}
	if p.Name == "" || !clean(p.Name, 120) {
		return invalid("Provider name must be 1–120 bytes.")
	}
	if p.Template != "" {
		if !strings.Contains(p.Template, "{q}") || strings.ContainsAny(strings.ReplaceAll(p.Template, "{q}", ""), "{}") {
			return invalid("Search templates must use {q} as the only placeholder.")
		}
		return validateURL(p.Template)
	}
	return nil
}

func (s *Shortcut) validate() error {
	if err := validateIcon(s.Icon); err != nil {
		return err
	}
	s.Keyword = key(s.Keyword)
	s.Provider = key(s.Provider)
	s.Name = strings.TrimSpace(s.Name)
	s.Category = strings.TrimSpace(s.Category)
	s.URL = strings.TrimSpace(s.URL)
	if !keyPattern.MatchString(s.Keyword) || !keyPattern.MatchString(s.Provider) {
		return invalid("Invalid keyword or provider. Start with a letter or digit and use up to 64 letters, digits, dots, underscores or hyphens.")
	}
	if s.Name == "" || !clean(s.Name, 120) || !clean(s.Category, 64) {
		return invalid("Use a name of 1–120 bytes and a category of at most 64 bytes.")
	}
	if len(s.Tags) > 20 || len(s.Aliases) > 20 {
		return invalid("Use at most 20 tags and 20 aliases.")
	}
	seen := map[string]bool{s.Keyword: true}
	for i, a := range s.Aliases {
		a = key(a)
		if seen[a] || !keyPattern.MatchString(a) {
			return invalid("Aliases must be valid, distinct keywords.")
		}
		seen[a] = true
		s.Aliases[i] = a
	}
	for i, t := range s.Tags {
		t = strings.TrimSpace(t)
		if t == "" || !clean(t, 64) {
			return invalid("Each tag must be 1–64 bytes.")
		}
		s.Tags[i] = t
	}
	if s.Tags == nil {
		s.Tags = []string{}
	}
	if s.Aliases == nil {
		s.Aliases = []string{}
	}
	return validateURL(s.URL)
}

func validateURL(raw string) error {
	if !clean(raw, 4096) || strings.ContainsAny(raw, "\\ ") || strings.ContainsAny(parameter.ReplaceAllString(raw, "x"), "{}") {
		return invalid("Use a URL up to 4096 bytes without spaces. Supported placeholders are {q} and {1} through {9}.")
	}
	// Parse the unexpanded URL so parameters can never choose the scheme or host.
	u, err := url.Parse(raw)
	if err != nil || (u.Scheme != "https" && u.Scheme != "http") || u.Hostname() == "" || u.User != nil || strings.ContainsAny(u.Host, "{}%") {
		return invalid("Enter an absolute HTTP or HTTPS URL with a fixed host and no credentials.")
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.Atoi(port); err != nil || n < 1 || n > 65535 {
			return invalid("Invalid URL port.")
		}
	}
	return nil
}

// Escape every argument as one component, even when it occurs in the path.
func expand(pattern, input string) (string, string) {
	words := strings.Fields(input)
	required := 0
	target := parameter.ReplaceAllStringFunc(pattern, func(p string) string {
		v := input
		if p != "{q}" {
			n := int(p[1] - '0')
			if n > len(words) {
				required = max(required, n)
				return ""
			}
			v = words[n-1]
		}
		if v == "" {
			required = max(required, 1)
		}
		return strings.ReplaceAll(url.QueryEscape(v), "+", "%20")
	})
	if required == 1 {
		return "", "Enter a search term or an argument."
	}
	if required > 1 {
		return "", fmt.Sprintf("This shortcut needs at least %d arguments.", required)
	}
	if len(target) > 16384 {
		return "", "The resulting URL is too long."
	}
	if strings.Contains(input, ".") && expandsDotSegment(pattern, target) {
		return "", "Choose a path value other than . or .."
	}
	return target, ""
}

// Escaped arguments preserve slash boundaries. Browsers normalize even encoded
// dot segments, so check the whole substituted segment before redirecting.
func expandsDotSegment(pattern, target string) bool {
	path := func(raw string) string {
		if i := strings.IndexAny(raw, "?#"); i >= 0 {
			return raw[:i]
		}
		return raw
	}
	remaining := path(target)
	for part := range strings.SplitSeq(path(pattern), "/") {
		segment, rest, _ := strings.Cut(remaining, "/")
		remaining = rest
		if strings.Contains(part, "{") {
			value, err := url.PathUnescape(segment)
			if err != nil || value == "." || value == ".." {
				return true
			}
		}
	}
	return false
}
