package discovery

import (
	"cmp"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"regexp"
	"strings"
	"time"

	"github.com/bochlab/waystone/internal/catalog"
)

func client(roots *x509.CertPool) *http.Client {
	return &http.Client{
		Timeout: 10 * time.Second,
		Transport: &http.Transport{
			TLSClientConfig: &tls.Config{RootCAs: roots, MinVersion: tls.VersionTLS12},
			IdleConnTimeout: time.Minute,
		},
		CheckRedirect: func(*http.Request, []*http.Request) error { return http.ErrUseLastResponse },
	}
}

var invalidList = errors.New("discovery API returned an invalid or oversized list")

// Do not expose request URLs, headers, or API response bodies in status messages.
func getList(ctx context.Context, c *http.Client, endpoint, token string, out any) error {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return errors.New("invalid discovery API endpoint")
	}
	req.Header.Set("Accept", "application/json")
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	resp, err := c.Do(req)
	if err != nil {
		return errors.New("could not reach discovery API")
	}
	defer resp.Body.Close()
	if resp.StatusCode != http.StatusOK {
		return fmt.Errorf("discovery API returned HTTP %d", resp.StatusCode)
	}
	const maxBytes = 8 << 20
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxBytes+1))
	if err != nil || len(body) > maxBytes || json.Unmarshal(body, out) != nil {
		return invalidList
	}
	return nil
}

// Pass incomplete candidates to the catalog too, so they count as skipped.
func candidate(key string, fields map[string]string, prefix, homepage, inferred string) catalog.DiscoveredShortcut {
	keyword := fields[prefix+"keyword"]
	target := cmp.Or(fields[prefix+"url"], fields[homepage+"href"], inferred)
	if u, err := url.Parse(target); err != nil || (u.Scheme != "https" && u.Scheme != "http") ||
		u.Hostname() == "" || u.User != nil || strings.Contains(u.Host, "*") || strings.ContainsAny(target, "{}") {
		target = ""
	}
	category, set := fields[prefix+"category"]
	if !set { // Empty means none, also for a service with a Homepage group
		category = fields[homepage+"group"]
	}
	return catalog.DiscoveredShortcut{
		Key: key,
		Shortcut: catalog.Shortcut{
			Provider: "go",
			Keyword:  keyword,
			Name:     cmp.Or(fields[prefix+"name"], fields[homepage+"name"], keyword),
			Category: category,
			URL:      target,
			Icon:     new(cmp.Or(fields[prefix+"icon"], fields[homepage+"icon"])),
		},
	}
}

var (
	dnsLabel = regexp.MustCompile(`^[a-z0-9](?:[a-z0-9-]{0,61}[a-z0-9])?$`)
	hostRule = regexp.MustCompile("^\\s*Host\\(\\s*(?:`([^`]+)`|\"([^\"]+)\")\\s*\\)\\s*$")
)

func traefikURL(rule string) string {
	match := hostRule.FindStringSubmatch(rule)
	if match == nil {
		return ""
	}
	return hostURL(cmp.Or(match[1], match[2]))
}

func hostURL(host string) string {
	if len(host) > 253 {
		return ""
	}
	host = strings.ToLower(host)
	for part := range strings.SplitSeq(host, ".") {
		if !dnsLabel.MatchString(part) {
			return ""
		}
	}
	return "https://" + host
}
