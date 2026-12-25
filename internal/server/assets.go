package server

import (
	"bytes"
	"compress/gzip"
	"io/fs"
	"mime"
	"net/http"
	"path"
	"strings"
	"sync"
	"time"
)

// staticFiles sends scripts, styles and logos compressed. Without this the first
// visit after an update downloads 370 KB of text instead of 115 KB.
// Fonts and photos are already compressed.
type staticFiles struct {
	fs    fs.FS
	plain http.Handler
	// Embedded files never change, so each one is compressed at most once.
	// All of them together take about 0.3 MB.
	gzipped sync.Map
}

func (s *staticFiles) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	name := strings.TrimPrefix(r.URL.Path, "/")
	ext := path.Ext(name)
	if ext != ".js" && ext != ".css" && ext != ".svg" {
		s.plain.ServeHTTP(w, r)
		return
	}
	w.Header().Set("Vary", "Accept-Encoding")
	if !strings.Contains(r.Header.Get("Accept-Encoding"), "gzip") {
		s.plain.ServeHTTP(w, r)
		return
	}
	body, ok := s.gzipped.Load(name)
	if !ok {
		raw, err := fs.ReadFile(s.fs, name)
		if err != nil {
			http.NotFound(w, r)
			return
		}
		var buf bytes.Buffer
		z := gzip.NewWriter(&buf)
		z.Write(raw)
		z.Close()
		body, _ = s.gzipped.LoadOrStore(name, buf.Bytes())
	}
	w.Header().Set("Content-Type", mime.TypeByExtension(ext))
	w.Header().Set("Content-Encoding", "gzip")
	http.ServeContent(w, r, "", time.Time{}, bytes.NewReader(body.([]byte)))
}
