package server

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/discovery"
)

func (s server) ready(ctx context.Context) bool {
	ctx, cancel := context.WithTimeout(ctx, 2*time.Second)
	defer cancel()
	return s.store.DB.Read.PingContext(ctx) == nil
}

var releaseVersion = regexp.MustCompile(`^v?[0-9]+\.[0-9]+\.[0-9]+(-(alpha|beta|rc)\.[0-9]+)?$`)

// Format only the fields safe to paste into a report. Never dump configuration.
func (s server) diagnostics(ctx context.Context, cfg Config, session auth.Session, sources []discovery.Status) string {
	version := cfg.Version
	if len(version) > 40 || !releaseVersion.MatchString(version) {
		version = "dev"
	}
	db := "unavailable"
	if s.ready(ctx) {
		db = "ready"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Waystone %s\nDatabase %s (%s)\n", version, s.store.Engine(), db)
	fmt.Fprintf(&b, "Local sign-in %t\nOpenID Connect %t\nAnonymous resolution %t\nMCP %t\n", !session.Open, session.OIDC, session.Anonymous, cfg.MCP)
	if len(sources) == 0 {
		b.WriteString("Discovery disabled\n")
	}
	for _, src := range sources {
		if src.Source != "docker" && src.Source != "kubernetes" {
			continue
		}
		if src.State != "pending" && src.State != "ok" && src.State != "error" {
			src.State = "unknown"
		}
		last := "none since startup"
		if !src.LastSync.IsZero() {
			last = src.LastSync.UTC().Format(time.RFC3339)
		}
		fmt.Fprintf(&b, "%s discovery %s, last success %s\n", src.Source, src.State, last)
	}
	return strings.TrimSpace(b.String())
}
