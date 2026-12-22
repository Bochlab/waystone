package server

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

type identityKey struct{}

func tool[In any](srv *mcp.Server, name, description string, call func(context.Context, auth.User, In) (any, error)) {
	mcp.AddTool(srv, &mcp.Tool{Name: name, Description: description}, func(ctx context.Context, req *mcp.CallToolRequest, in In) (*mcp.CallToolResult, any, error) {
		user, ok := ctx.Value(identityKey{}).(auth.User)
		if !ok {
			return nil, nil, errors.New("missing identity")
		}
		out, err := call(ctx, user, in)
		if err != nil {
			return nil, nil, safeError(err)
		}
		// Before SEP-2106 only objects are valid structuredContent. Keep the
		// same JSON text for clients that read lists and deletion results.
		switch out.(type) {
		case []catalog.Shortcut, []catalog.Provider, string:
			if req.ProtocolVersion() < "2026-07-28" {
				data, err := json.Marshal(out)
				if err != nil {
					return nil, nil, safeError(err)
				}
				return &mcp.CallToolResult{Content: []mcp.Content{&mcp.TextContent{Text: string(data)}}}, nil, nil
			}
		}
		return nil, out, nil
	})
}

type shortcutInput struct {
	EditVersion *int64   `json:"editVersion,omitempty" jsonschema:"For updates, supply the editVersion from the last read to reject stale changes."`
	ID          string   `json:"id,omitempty" jsonschema:"Existing ID required for update only"`
	Provider    string   `json:"provider" jsonschema:"Provider key e.g. go"`
	Keyword     string   `json:"keyword"`
	Name        string   `json:"name"`
	Icon        *string  `json:"icon,omitempty" jsonschema:"Bundled icon ID from list_icons. Omit to keep the current icon or send an empty string for automatic matching."`
	URL         string   `json:"url" jsonschema:"HTTP(S) URL with optional {q} or {1} through {9} parameters"`
	Aliases     []string `json:"aliases,omitempty"`
	Tags        []string `json:"tags,omitempty"`
	Category    string   `json:"category,omitempty"`
	Personal    bool     `json:"personal" jsonschema:"Set true for a private shortcut. Only admins can write shared shortcuts."`
	Favorite    bool     `json:"favorite,omitempty"`
}

type pageInput struct {
	Limit  *int `json:"limit,omitempty" jsonschema:"Maximum results, 1 to 500. Defaults to 500."`
	Offset int  `json:"offset,omitempty" jsonschema:"Number of matching shortcuts to skip. Defaults to zero."`
}

func (p pageInput) size() int {
	if p.Limit != nil {
		return *p.Limit
	}
	return catalog.MaxPageSize
}

func (s server) mcpHandler(version string) http.Handler {
	srv := mcp.NewServer(&mcp.Implementation{Name: "waystone", Version: version}, nil)
	tool(srv, "list_icons", "List bundled icon IDs with display names and aliases for shortcuts and providers.", func(context.Context, auth.User, struct{}) (any, error) {
		return catalog.Icons(), nil
	})
	tool(srv, "list_shortcuts", "List a page of visible shortcuts.", func(ctx context.Context, u auth.User, in pageInput) (any, error) {
		return s.store.ShortcutsPage(ctx, u, "", in.size(), in.Offset)
	})
	tool(srv, "search_shortcuts", "Search a page of visible shortcuts by text.", func(ctx context.Context, u auth.User, in struct {
		pageInput
		Query string `json:"query"`
	}) (any, error) {
		return s.store.ShortcutsPage(ctx, u, in.Query, in.size(), in.Offset)
	})
	tool(srv, "resolve_shortcut", "Preview where a browser query goes without visiting or counting it.", func(ctx context.Context, u auth.User, in struct {
		Provider string `json:"provider"`
		Query    string `json:"query"`
		Limit    *int   `json:"limit,omitempty" jsonschema:"Maximum suggestions, 1 to 50. Defaults to 5."`
	}) (any, error) {
		start := s.metrics.start()
		out, err := s.store.Preview(ctx, u, in.Provider, in.Query, in.Limit)
		s.metrics.record(start, false, out.URL != "", err != nil)
		return out, err
	})
	for _, name := range []string{"create_shortcut", "update_shortcut"} {
		tool(srv, name, "Write a complete shortcut. Supply id only when updating. Omitted optional fields reset except icon.", func(ctx context.Context, u auth.User, in shortcutInput) (any, error) {
			if (name == "create_shortcut") != (in.ID == "") {
				return nil, &catalog.Problem{Status: 400, Message: "Supply id only for updates."}
			}
			return s.store.SaveShortcut(ctx, u, in.ID, catalog.Shortcut{
				EditVersion: in.EditVersion, Provider: in.Provider, Keyword: in.Keyword, Name: in.Name, Icon: in.Icon, URL: in.URL, Aliases: in.Aliases,
				Tags: in.Tags, Category: in.Category, Personal: in.Personal, Favorite: in.Favorite,
			})
		})
	}
	tool(srv, "list_providers", "List configured search providers.", func(ctx context.Context, u auth.User, _ struct{}) (any, error) {
		return s.store.Providers(ctx)
	})
	tool(srv, "save_provider", "Admin only. Create or replace a provider. Omit id for creation.", func(ctx context.Context, u auth.User, in struct {
		ID          string  `json:"id,omitempty"`
		EditVersion *int64  `json:"editVersion,omitempty" jsonschema:"For updates, supply the editVersion from the last read to reject stale changes."`
		Key         string  `json:"key"`
		Name        string  `json:"name"`
		Icon        *string `json:"icon,omitempty" jsonschema:"Bundled icon ID from list_icons. Omit to keep the current icon or send an empty string for automatic matching."`
		Template    string  `json:"template" jsonschema:"Search URL containing {q}, or empty for suggestions"`
		Enabled     bool    `json:"enabled"`
	}) (any, error) {
		return s.store.SaveProvider(ctx, u, in.ID, catalog.Provider{EditVersion: in.EditVersion, Key: in.Key, Name: in.Name, Icon: in.Icon, Template: in.Template, Enabled: in.Enabled})
	})
	tool(srv, "delete_provider", "Admin only. Remove an empty, non-default provider.", func(ctx context.Context, u auth.User, in struct {
		ID string `json:"id"`
	}) (any, error) {
		return "Deleted", s.store.DeleteProvider(ctx, u, in.ID)
	})
	handler := mcp.NewStreamableHTTPHandler(func(*http.Request) *mcp.Server { return srv }, &mcp.StreamableHTTPOptions{Stateless: true, JSONResponse: true})
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		u, err := s.accounts.Bearer(r)
		if err != nil {
			w.Header().Set("WWW-Authenticate", `Bearer realm="Waystone"`)
			respond(w, nil, err)
			return
		}
		handler.ServeHTTP(w, r.WithContext(context.WithValue(r.Context(), identityKey{}, *u)))
	})
}
