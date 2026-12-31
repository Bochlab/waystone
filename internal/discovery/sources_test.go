package discovery

import (
	"encoding/json"
	"encoding/pem"
	"io"
	"net"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDocker(t *testing.T) {
	s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Path != "/containers/json" || r.URL.Query().Get("filters") != `{"label":["waystone.keyword"]}` || r.Header.Get("Authorization") != "" {
			t.Error("unexpected proxy request")
		}
		io.WriteString(w, `[
		  {"Names":["/off"],"State":"exited","Labels":{"waystone.keyword":"off","waystone.url":"https://off.example.com"}},
		  {"Names":["/hidden"], "Labels":{"homepage.href":"https://hidden.example.com"}},
		  {"Names":["/photos-1"], "Labels":{"com.docker.compose.project":"lab","com.docker.compose.service":"photos","waystone.keyword":"photos","homepage.href":"https://photos.example.com","homepage.name":"Immich","homepage.group":"Media"}},
		  {"Names":["/photos-2"], "Labels":{"com.docker.compose.project":"lab","com.docker.compose.service":"photos","waystone.keyword":"photos","homepage.href":"https://photos.example.com","homepage.name":"Immich","homepage.group":"Media"}},
		  {"Names":["/docs"],"Labels":{"waystone.keyword":"docs","Traefik.HTTP.Routers.Docs.Rule":"Host(\"docs.example.com\")","waystone.category":"","homepage.group":"Media"}},
		  {"Names":["/wiki"],"Labels":{"waystone.keyword":"wiki","waystone.url":"http://wiki.example.com:8000/path","homepage.href":"https://other.example.com","homepage.group":"Media","waystone.name":"My wiki","waystone.category":"Work","waystone.icon":"wiki-js","homepage.icon":"mdi-book"}},
		  {"Names":["/duplicate"],"Labels":{"waystone.keyword":"two","traefik.http.routers.a.rule":"Host(\"one.example.com\")","traefik.http.routers.b.rule":"Host(\"two.example.com\")"}}
		]`)
	}))
	defer s.Close()
	poll, err := Docker(s.URL + "/")
	if err != nil {
		t.Fatal(err)
	}
	items, err := poll(t.Context())
	if err != nil || len(items) != 4 {
		t.Fatalf("expected four candidates, got %d (%v)", len(items), err)
	}
	if p := items[0].Shortcut; items[0].Identifier != "photos-1" || items[0].Key != "compose/lab/photos" || p.Name != "Immich" || p.Category != "Media" || p.URL != "https://photos.example.com" || p.Provider != "go" || p.Personal {
		t.Fatal("unexpected Compose shortcut")
	}
	if items[1].Key != "container/docs" || items[1].Shortcut.URL != "https://docs.example.com" || items[1].Shortcut.Name != "docs" || items[1].Shortcut.Category != "" {
		t.Fatal("expected a shortcut from the Traefik rule, without a category")
	}
	if p := items[2].Shortcut; p.Name != "My wiki" || p.Category != "Work" || *p.Icon != "wiki-js" || p.URL != "http://wiki.example.com:8000/path" {
		t.Fatal("explicit Waystone fields must win")
	}
	if items[3].Shortcut.URL != "" {
		t.Fatal("inferred a URL for multiple Traefik routers")
	}
}

func TestKubernetes(t *testing.T) {
	const path = "/apis/networking.k8s.io/v1/namespaces/media/ingresses"
	s := httptest.NewTLSServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != "GET" || r.URL.Query().Get("limit") == "" {
			t.Error("expected a paginated list request")
		}
		token := r.Header.Get("Authorization")
		switch r.URL.Path {
		case path:
			switch r.URL.Query().Get("continue") {
			case "":
				io.WriteString(w, `{"metadata":{"continue":"more+=&"},"items":[
				  {"metadata":{"name":"photos","annotations":{"waystone.bochlab.dev/keyword":"photos","gethomepage.dev/name":"Immich","gethomepage.dev/group":"Media","gethomepage.dev/icon":"immich.png"}},"spec":{"rules":[{"host":"photos.example.com","http":{"paths":[{"path":"/"}]}}]}},
				  {"metadata":{"name":"unrelated","annotations":{"gethomepage.dev/href":"https://hidden.example.com"}}}
				]}`)
			case "more+=&":
				if token == "Bearer rotated" {
					http.Error(w, "private server body", http.StatusForbidden)
					return
				}
				if token != "Bearer initial" {
					t.Error("missing service account header")
				}
				io.WriteString(w, `{"items":[{"metadata":{"name":"wiki","annotations":{"waystone.bochlab.dev/keyword":"wiki","waystone.bochlab.dev/url":"https://wiki.example.com/help"}}}]}`)
			default:
				t.Error("unexpected continuation token")
			}
		case "/apis/gateway.networking.k8s.io/v1/namespaces/media/httproutes":
			io.WriteString(w, `{"items":[{"metadata":{"name":"git","annotations":{"waystone.bochlab.dev/keyword":"git"}},"spec":{"hostnames":["git.example.com"],"rules":[{"matches":[{"path":{"type":"PathPrefix","value":"/"}}]}]}}]}`)
		case "/apis/traefik.io/v1alpha1/namespaces/media/ingressroutes":
			io.WriteString(w, `{"items":[{"metadata":{"name":"books","annotations":{"waystone.bochlab.dev/keyword":"books"}},"spec":{"routes":[{"match":"Host(\"books.example.com\")"}]}}]}`)
		default:
			t.Error("unexpected Kubernetes list path")
		}
	}))
	defer s.Close()
	host, port, err := net.SplitHostPort(s.Listener.Addr().String())
	if err != nil {
		t.Fatal(err)
	}
	t.Setenv("KUBERNETES_SERVICE_HOST", host)
	t.Setenv("KUBERNETES_SERVICE_PORT_HTTPS", "")
	t.Setenv("KUBERNETES_SERVICE_PORT", port)
	dir := t.TempDir()
	write := func(file string, body []byte) {
		if err := os.WriteFile(filepath.Join(dir, file), body, 0600); err != nil {
			t.Fatal(err)
		}
	}
	write("ca.crt", pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: s.Certificate().Raw}))
	write("token", []byte("initial\n"))
	poll, err := kubernetes([]string{"media"}, []string{"ingresses", "httproutes", "ingressroutes"}, dir)
	if err != nil {
		t.Fatal(err)
	}
	items, err := poll(t.Context())
	if err != nil || len(items) != 4 {
		t.Fatalf("expected four candidates, got %d (%v)", len(items), err)
	}
	if items[0].Identifier != "ingresses/media/photos" || items[0].Key != "ingresses/media/photos" || items[0].Shortcut.Name != "Immich" || items[0].Shortcut.Category != "Media" || *items[0].Shortcut.Icon != "immich.png" {
		t.Fatal("incorrect identity or metadata")
	}
	for i, host := range []string{"photos", "wiki", "git", "books"} {
		want := "https://" + host + ".example.com"
		if host == "wiki" {
			want += "/help"
		}
		if items[i].Shortcut.URL != want {
			t.Errorf("expected %s", want)
		}
	}
	write("token", []byte("rotated"))
	items, err = poll(t.Context())
	if items != nil || err == nil || err.Error() != "listing ingresses: discovery API returned HTTP 403" {
		t.Error("token rotation or full snapshot guarantee failed")
	}
}

func TestDockerRejectsBadResponses(t *testing.T) {
	for name, body := range map[string]string{
		"trailing": "[] 0", "null": "null", "truncated": "[", "oversized": "[" + strings.Repeat(" ", 8<<20) + "]", "redirect": "",
		"null item": "[null]", "missing name": "[{}]", "empty name": `[{"Names":["/"]}]`,
	} {
		t.Run(name, func(t *testing.T) {
			s := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path != "/containers/json" {
					t.Error("followed API redirect")
				}
				if name == "redirect" {
					http.Redirect(w, r, "/other", http.StatusTemporaryRedirect)
					return
				}
				io.WriteString(w, body)
			}))
			defer s.Close()
			poll, err := Docker(s.URL)
			if err != nil {
				t.Fatal(err)
			}
			if items, err := poll(t.Context()); err == nil || items != nil || strings.Contains(err.Error(), s.URL) {
				t.Error("expected a safe list error")
			}
		})
	}
}

func TestInvalidSources(t *testing.T) {
	for _, endpoint := range []string{"", "unix:///var/run/docker.sock", "https://user:password@proxy", "http://proxy/other", "http://proxy?x=y", "http://proxy#fragment", "http://proxy:65536"} {
		if _, err := Docker(endpoint); err == nil {
			t.Error("accepted invalid Docker origin")
		}
	}
	for _, ns := range []string{"", "*", "namespace/other", "..", "media?limit=1", "-foo"} {
		if _, err := Kubernetes([]string{ns}, []string{"ingresses"}); err == nil || !strings.Contains(err.Error(), "namespace") {
			t.Error("accepted invalid namespace")
		}
	}
	if _, err := Kubernetes([]string{"media"}, []string{"pods"}); err == nil || !strings.Contains(err.Error(), "route type") {
		t.Error("accepted unsupported resource")
	}
}

func TestTraefikRule(t *testing.T) {
	if traefikURL("Host(`site.example.com`)") != "https://site.example.com" {
		t.Error("did not match simple Host rule")
	}
	for _, rule := range []string{"", "Host(`*.example.com`)", "Host(`x.example.com`) && PathPrefix(`/other`)", "Host(`x.example.com:443`)", "Host(``)", "Host(`x.example.com`) || Host(`y.example.com`)"} {
		if traefikURL(rule) != "" {
			t.Errorf("accepted ambiguous rule %q", rule)
		}
	}
}

func TestAmbiguousDestinations(t *testing.T) {
	for _, test := range []struct{ resource, spec string }{
		{"ingresses", `{"rules":[{"host":"*.example.com"}]}`},
		{"ingresses", `{"rules":[{"host":"one.example.com"},{"host":"two.example.com"}]}`},
		{"ingresses", `{"rules":[{"host":"one.example.com","http":{"paths":[{"path":"/docs"}]}}]}`},
		{"httproutes", `{"hostnames":["one.example.com","two.example.com"]}`},
		{"httproutes", `{"hostnames":["one.example.com"],"rules":[{"matches":[{"method":"POST"}]}]}`},
		{"httproutes", `{"hostnames":["one.example.com"],"rules":[{"matches":[{"path":{"value":"/docs"}}]}]}`},
		{"ingressroutes", `{"routes":[{"match":"Host(\"one.example.com\")"},{"match":"Host(\"two.example.com\")"}]}`},
	} {
		var item route
		if err := json.Unmarshal([]byte(test.spec), &item.Spec); err != nil {
			t.Fatal(err)
		}
		if item.infer(test.resource) != "" {
			t.Errorf("inferred an ambiguous URL from %s", test.spec)
		}
	}
	for _, uri := range []string{"https://user@site.example.com", "https://example.com/{q}", "file:///example", "https://*.example.com"} {
		s := candidate("a", map[string]string{"waystone.url": uri}, "waystone.", "homepage.", "https://good.example.com")
		if s.Shortcut.URL != "" {
			t.Error("accepted a non-static URL or fell back from an invalid override")
		}
	}
}
