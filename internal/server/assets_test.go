package server

import (
	"compress/gzip"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"testing/fstest"
)

func TestCompressedAssets(t *testing.T) {
	assets := fstest.MapFS{"assets/app.js": {Data: []byte("console.log('a')")}, "assets/photo.webp": {Data: []byte("photo")}}
	files := &staticFiles{fs: assets, plain: http.FileServerFS(assets)}
	for _, test := range []struct{ path, accept, encoding, body string }{
		{"/assets/app.js", "gzip, br", "gzip", "console.log('a')"},
		{"/assets/app.js", "gzip, br", "gzip", "console.log('a')"}, // Again, from memory.
		{"/assets/app.js", "", "", "console.log('a')"},
		{"/assets/photo.webp", "gzip, br", "", "photo"},
	} {
		w := httptest.NewRecorder()
		r := httptest.NewRequest("GET", test.path, nil)
		r.Header.Set("Accept-Encoding", test.accept)
		files.ServeHTTP(w, r)
		if w.Code != 200 || w.Header().Get("Content-Encoding") != test.encoding {
			t.Fatal(test, w.Code, w.Header())
		}
		var body io.Reader = w.Body
		if test.encoding != "" {
			z, err := gzip.NewReader(body)
			if err != nil {
				t.Fatal(err)
			}
			body = z
		}
		if got, err := io.ReadAll(body); err != nil || string(got) != test.body {
			t.Fatal(test, string(got), err)
		}
	}
}
