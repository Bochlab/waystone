// Package server connects the browser UI and API to the same catalog.
package server

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"mime"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"sync"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/httpjson"
	"github.com/go-chi/chi/v5"
)

type server struct {
	accounts  *auth.Service
	store     catalog.Store
	index     []byte
	uploads   chan struct{}
	uploaders *sync.Map
	imports   chan struct{}
	exports   chan struct{}
	exporters *sync.Map
	metrics   *metrics
}

type Config struct {
	BaseURL, AllowedHosts string
	Version               string
	MCP, Metrics          bool
}

func New(accounts *auth.Service, store catalog.Store, assets fs.FS, syncer *discovery.Service, cfg Config) (http.Handler, error) {
	hosts, err := allowedHosts(cfg.BaseURL, cfg.AllowedHosts)
	if err != nil {
		return nil, err
	}
	index, err := fs.ReadFile(assets, "index.html")
	if err != nil {
		return nil, err
	}
	s := server{accounts: accounts, store: store, index: index,
		uploads: make(chan struct{}, 4), uploaders: new(sync.Map),
		imports: make(chan struct{}, 1),
		// Two of the four database readers. A slow download holds one until it ends.
		exports: make(chan struct{}, 2), exporters: new(sync.Map)}
	if cfg.Metrics {
		s.metrics = &metrics{}
	}
	r := chi.NewRouter()
	r.Use(headers, hosts.check, http.NewCrossOriginProtection().Handler)
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) { w.Write([]byte("ok")) })
	r.Get("/readyz", func(w http.ResponseWriter, r *http.Request) {
		if !s.ready(r.Context()) {
			w.WriteHeader(503)
			return
		}
		w.Write([]byte("ok"))
	})
	r.Get("/", s.page)
	files := http.FileServerFS(assets)
	static := staticFiles{fs: assets, plain: files}
	r.Get("/assets/*", func(w http.ResponseWriter, r *http.Request) {
		info, err := fs.Stat(assets, strings.TrimPrefix(r.URL.Path, "/"))
		if err != nil || !info.Mode().IsRegular() {
			http.NotFound(w, r)
			return
		}
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		static.ServeHTTP(w, r)
	})
	r.Get("/waystone.svg", files.ServeHTTP)
	r.Get("/licenses.txt", files.ServeHTTP)
	accounts.Routes(r, func(session *auth.Session) {
		session.MCP = cfg.MCP
		if session.User != nil {
			rev := store.Revision(session.User.ID)
			session.DirectoryRevision, session.UsageRevision = rev.Directory, rev.Usage
		}
	})
	r.Get("/s/{provider}", s.resolve)
	r.Get("/api/resolve", s.resolve)
	r.Get("/api/diagnostics", s.protectedAdmin(func(w http.ResponseWriter, r *http.Request, session auth.Session) {
		respond(w, map[string]string{"summary": s.diagnostics(r.Context(), cfg, session, syncer.Status(false))}, nil)
	}))
	r.Get("/api/discovery", s.signedIn(func(w http.ResponseWriter, _ *http.Request, session auth.Session) {
		if !session.User.Admin {
			httpjson.Error(w, 403, "Administrator access required.")
			return
		}
		respond(w, syncer.Status(!session.Open), nil)
	}))
	r.Post("/api/discovery/sync", s.signedIn(func(w http.ResponseWriter, r *http.Request, session auth.Session) {
		if !session.User.Admin {
			httpjson.Error(w, 403, "Administrator access required.")
			return
		}
		if session.User.TokenReadOnly {
			httpjson.Error(w, 403, "Use a read/write token to start a sync.")
			return
		}
		if !httpjson.Read(w, r, &struct{}{}) {
			return
		}
		err := syncer.SyncNow(r.Context())
		if errors.Is(err, discovery.ErrBusy) {
			err = &catalog.Problem{Status: 409, Message: "A sync is still running. Try again in a moment."}
		}
		respond(w, syncer.Status(!session.Open), err)
	}))
	r.Get("/api/icons", s.private(func(w http.ResponseWriter, _ *http.Request, _ auth.User) {
		respond(w, catalog.Icons(), nil)
	}))
	r.Get("/api/usage", s.private(func(w http.ResponseWriter, r *http.Request, user auth.User) {
		counts, err := s.store.Usage(r.Context(), user)
		respond(w, counts, err)
	}))
	r.Get("/api/providers", s.private(s.providers))
	r.Post("/api/providers", s.private(s.providers))
	r.Put("/api/providers/{id}", s.private(s.providers))
	r.Delete("/api/providers/{id}", s.private(s.providers))
	r.Get("/api/shortcuts", s.private(s.shortcuts))
	r.Post("/api/shortcuts", s.private(s.shortcuts))
	r.Put("/api/shortcuts/{id}", s.private(s.shortcuts))
	r.Delete("/api/shortcuts/{id}", s.private(s.shortcuts))
	r.Put("/api/shortcuts/{id}/favorite", s.private(s.favorite))
	r.Get("/api/export", s.private(s.export))
	// A distinct path prevents older servers from ignoring the selection and sending shared data.
	r.Get("/api/export/personal", s.private(s.export))
	r.Post("/api/import", s.private(s.importData))
	r.Post("/api/import/preview", s.private(s.importData))
	if cfg.Metrics {
		r.Get("/api/metrics", s.protectedAdmin(func(w http.ResponseWriter, _ *http.Request, _ auth.Session) {
			respond(w, s.report(syncer), nil)
		}))
	}
	if cfg.MCP {
		r.Handle("/mcp", s.mcpHandler(cfg.Version))
	}
	return r, nil
}

func headers(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		h := w.Header()
		h.Set("Cache-Control", "no-store")
		h.Set("Referrer-Policy", "no-referrer")
		h.Set("X-Content-Type-Options", "nosniff")
		h.Set("X-Frame-Options", "DENY")
		h.Set("Content-Security-Policy", "default-src 'self'; style-src 'self'; img-src 'self' data:; font-src 'self' data:; frame-ancestors 'none'; object-src 'none'; base-uri 'none'; form-action 'self'")
		if r.Method == "POST" || r.Method == "PUT" {
			media, _, _ := mime.ParseMediaType(r.Header.Get("Content-Type"))
			if media != "application/json" {
				httpjson.Error(w, 415, "Send JSON with Content-Type application/json.")
				return
			}
			limit := int64(128 << 10)
			if r.URL.Path == "/api/import" || r.URL.Path == "/api/import/preview" {
				limit = catalog.MaxImportBytes
				if r.ContentLength > limit {
					httpjson.Error(w, 413, "Split the import into requests of at most 1 MiB each.")
					return
				}
			}
			r.Body = http.MaxBytesReader(w, r.Body, limit)
		}
		next.ServeHTTP(w, r)
	})
}

func (s server) page(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Write(s.index)
}

func safeError(err error) *catalog.Problem {
	var problem *catalog.Problem
	if errors.As(err, &problem) {
		return problem
	}
	if errors.Is(err, auth.ErrUnauthorized) {
		return &catalog.Problem{Status: 401, Message: "Invalid API token."}
	}
	if !errors.Is(err, context.Canceled) {
		slog.Error("operation failed", "type", fmt.Sprintf("%T", err))
	}
	return &catalog.Problem{Status: 500, Message: httpjson.ServerFailure}
}

func respond(w http.ResponseWriter, result any, err error) {
	if err != nil {
		p := safeError(err)
		httpjson.Error(w, p.Status, p.Message)
		return
	}
	if result == nil {
		w.WriteHeader(204)
		return
	}
	httpjson.Write(w, 200, result)
}

func (s server) private(fn func(http.ResponseWriter, *http.Request, auth.User)) http.HandlerFunc {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request, session auth.Session) {
		fn(w, r, *session.User)
	})
}

func (s server) protectedAdmin(fn func(http.ResponseWriter, *http.Request, auth.Session)) http.HandlerFunc {
	return s.signedIn(func(w http.ResponseWriter, r *http.Request, session auth.Session) {
		if session.Open || !session.User.Admin {
			httpjson.Error(w, 403, "A signed-in administrator is required.")
			return
		}
		fn(w, r, session)
	})
}

func (s server) signedIn(fn func(http.ResponseWriter, *http.Request, auth.Session)) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := s.accounts.Session(r)
		if err != nil {
			respond(w, nil, err)
			return
		}
		if session.User == nil {
			httpjson.Error(w, 401, "Sign in first.")
			return
		}
		if !checkAccount(w, r, session.User.ID) {
			return
		}
		fn(w, r, session)
	}
}

func checkAccount(w http.ResponseWriter, r *http.Request, id string) bool {
	if account := r.Header.Get("X-Waystone-Account"); account != "" && account != id {
		httpjson.Error(w, 409, "Account changed. Reload the directory.")
		return false
	}
	return true
}

func (s server) resolve(w http.ResponseWriter, r *http.Request) {
	start := s.metrics.start()
	provider := chi.URLParam(r, "provider")
	navigate := provider != ""
	session, err := s.accounts.Session(r)
	if err != nil {
		if !errors.Is(err, auth.ErrUnauthorized) {
			s.metrics.record(start, navigate, false, true)
		}
		respond(w, nil, err)
		return
	}
	if session.User == nil && !session.Anonymous {
		if navigate {
			http.Redirect(w, r, "/?next="+url.QueryEscape(r.URL.RequestURI()), http.StatusFound)
		} else {
			httpjson.Error(w, 401, "Sign in first.")
		}
		return
	}
	user := auth.User{}
	if session.User != nil {
		user = *session.User
	}
	if !navigate && !checkAccount(w, r, user.ID) {
		return
	}
	query := r.URL.Query()
	var result catalog.Resolution
	if navigate {
		result, err = s.store.Resolve(r.Context(), user, provider, query.Get("q"), true)
	} else {
		var limit *int
		if query.Has("limit") {
			n, parseErr := strconv.Atoi(query.Get("limit"))
			if parseErr != nil {
				s.metrics.record(start, false, false, true)
				httpjson.Error(w, 400, "Invalid suggestion limit.")
				return
			}
			limit = &n
		}
		result, err = s.store.Preview(r.Context(), user, query.Get("provider"), query.Get("q"), limit)
	}
	s.metrics.record(start, navigate, result.URL != "", err != nil)
	if err != nil || !navigate {
		respond(w, result, err)
		return
	}
	if result.URL == "" {
		s.page(w, r)
		return
	}
	http.Redirect(w, r, result.URL, http.StatusFound)
}

func (s server) providers(w http.ResponseWriter, r *http.Request, user auth.User) {
	id := chi.URLParam(r, "id")
	switch r.Method {
	case "GET":
		result, err := s.store.Providers(r.Context())
		respond(w, result, err)
	case "DELETE":
		respond(w, nil, s.store.DeleteProvider(r.Context(), user, id))
	default:
		item := catalog.Provider{Enabled: true}
		if !httpjson.Read(w, r, &item) {
			return
		}
		result, err := s.store.SaveProvider(r.Context(), user, id, item)
		respond(w, result, err)
	}
}

func (s server) shortcuts(w http.ResponseWriter, r *http.Request, user auth.User) {
	id := chi.URLParam(r, "id")
	switch r.Method {
	case "GET":
		q := r.URL.Query()
		limit, offset := catalog.MaxPageSize, 0
		var err error
		if q.Has("limit") {
			limit, err = strconv.Atoi(q.Get("limit"))
		}
		if err == nil && q.Has("offset") {
			offset, err = strconv.Atoi(q.Get("offset"))
		}
		if err != nil {
			httpjson.Error(w, 400, "Use whole numbers for limit and offset.")
			return
		}
		if q.Has("after") {
			after := q.Get("after")
			if after == "" || len(after) > 128 || q.Has("offset") || q.Has("q") {
				httpjson.Error(w, 400, "Supply the last ID without q or offset.")
				return
			}
			result, err := s.store.ShortcutsAfter(r.Context(), user, after, limit)
			respond(w, result, err)
			return
		}
		result, err := s.store.ShortcutsPage(r.Context(), user, q.Get("q"), limit, offset)
		respond(w, result, err)
	case "DELETE":
		respond(w, nil, s.store.DeleteShortcut(r.Context(), user, id))
	default:
		item := catalog.Shortcut{Provider: "go", Personal: !user.Admin}
		if !httpjson.Read(w, r, &item) {
			return
		}
		result, err := s.store.SaveShortcut(r.Context(), user, id, item)
		respond(w, result, err)
	}
}

func (s server) favorite(w http.ResponseWriter, r *http.Request, user auth.User) {
	var input struct {
		Favorite bool `json:"favorite"`
	}
	if !httpjson.Read(w, r, &input) {
		return
	}
	respond(w, nil, s.store.Favorite(r.Context(), user, chi.URLParam(r, "id"), input.Favorite))
}

func transferBusy(w http.ResponseWriter) {
	w.Header().Set("Retry-After", "2")
	httpjson.Error(w, 429, "Another transfer of this kind is running. Try again in a moment.")
}

// Streaming a snapshot to a slow client holds a database reader. Reserve
// separate slots so imports and exports can overlap without using every reader.
func admitTransfer(w http.ResponseWriter, slot chan struct{}) bool {
	select {
	case slot <- struct{}{}:
		return true
	default:
		transferBusy(w)
		return false
	}
}

func (s server) export(w http.ResponseWriter, r *http.Request, user auth.User) {
	format := strings.ToLower(r.URL.Query().Get("format"))
	if format == "" {
		format = "json"
	}
	if format != "json" && format != "yaml" {
		httpjson.Error(w, 400, "Choose JSON or YAML.")
		return
	}
	// One per account, so a slow download never blocks other people's exports alone.
	if _, busy := s.exporters.LoadOrStore(user.ID, struct{}{}); busy {
		transferBusy(w)
		return
	}
	defer s.exporters.Delete(user.ID)
	if !admitTransfer(w, s.exports) {
		return
	}
	defer func() { <-s.exports }()
	version := 1
	if r.URL.Query().Has("version") {
		version, _ = strconv.Atoi(r.URL.Query().Get("version"))
	}
	parts := r.URL.Query().Get("parts") == "true"
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	if !parts {
		w.Header().Set("Content-Disposition", `attachment; filename="waystone.`+format+`"`)
		if format == "yaml" {
			w.Header().Set("Content-Type", "application/yaml")
		}
	}
	started := false
	options := catalog.ExportOptions{Format: format, Version: version, Parts: parts, PersonalOnly: r.URL.Path == "/api/export/personal"}
	err := s.store.WriteExport(r.Context(), user, options, func(data []byte) error {
		if parts {
			separator := "["
			if started {
				separator = ","
			}
			if _, err := w.Write([]byte(separator)); err != nil {
				return err
			}
		}
		started = true
		_, err := w.Write(data)
		return err
	})
	if err != nil {
		if !started {
			w.Header().Del("Content-Disposition")
			respond(w, nil, err)
			return
		}
		// Never finish a partial snapshot or append error details to it.
		panic(http.ErrAbortHandler)
	}
	if parts {
		w.Write([]byte("]"))
	}
}

func (s server) importData(w http.ResponseWriter, r *http.Request, user auth.User) {
	// Bound buffered request bodies separately from catalog work, one per account.
	if _, busy := s.uploaders.LoadOrStore(user.ID, struct{}{}); busy {
		transferBusy(w)
		return
	}
	defer s.uploaders.Delete(user.ID)
	if !admitTransfer(w, s.uploads) {
		return
	}
	defer func() { <-s.uploads }()
	var input struct {
		Data string `json:"data"`
	}
	if !httpjson.Read(w, r, &input) || !admitTransfer(w, s.imports) {
		return
	}
	defer func() { <-s.imports }()
	// A separate route makes a preview safe even against older servers
	// that ignore query parameters and commit every POST to /api/import.
	if r.URL.Path == "/api/import/preview" {
		counts, err := s.store.PreviewImport(r.Context(), user, input.Data)
		if err != nil {
			p := safeError(err)
			httpjson.Error(w, p.Status, fmt.Sprintf("%d shortcuts, %d providers. %s", counts.Shortcuts, counts.Providers, p.Message))
			return
		}
		respond(w, counts, nil)
		return
	}
	if r.URL.Query().Has("preview") {
		httpjson.Error(w, 400, "Use /api/import/preview to check a file without importing it.")
		return
	}
	result, err := s.store.Import(r.Context(), user, input.Data)
	respond(w, result, err)
}
