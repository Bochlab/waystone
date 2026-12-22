package discovery

import (
	"cmp"
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"net/http"
	"net/url"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"time"

	"github.com/bochlab/waystone/internal/catalog"
)

var groups = map[string]string{
	"ingresses":     "networking.k8s.io/v1",
	"httproutes":    "gateway.networking.k8s.io/v1",
	"ingressroutes": "traefik.io/v1alpha1",
}

// Kubernetes lists only the selected route types in explicitly named namespaces.
func Kubernetes(namespaces, resources []string) (func(context.Context) ([]catalog.DiscoveredShortcut, error), error) {
	return kubernetes(namespaces, resources, "/var/run/secrets/kubernetes.io/serviceaccount")
}

func kubernetes(namespaces, resources []string, account string) (func(context.Context) ([]catalog.DiscoveredShortcut, error), error) {
	if len(namespaces) == 0 || len(resources) == 0 {
		return nil, errors.New("Kubernetes discovery requires namespaces and route types")
	}
	for i, ns := range namespaces {
		if !dnsLabel.MatchString(ns) || slices.Contains(namespaces[:i], ns) {
			return nil, errors.New("invalid Kubernetes discovery namespace")
		}
	}
	for i, resource := range resources {
		if groups[resource] == "" || slices.Contains(resources[:i], resource) {
			return nil, errors.New("invalid Kubernetes discovery route type")
		}
	}

	host := os.Getenv("KUBERNETES_SERVICE_HOST")
	port := cmp.Or(os.Getenv("KUBERNETES_SERVICE_PORT_HTTPS"), os.Getenv("KUBERNETES_SERVICE_PORT"))
	n, err := strconv.ParseUint(port, 10, 16)
	if err != nil || n == 0 || net.ParseIP(host) == nil {
		return nil, errors.New("could not determine in-cluster Kubernetes API address")
	}
	base := "https://" + net.JoinHostPort(host, port) + "/apis/"
	ca, err := os.ReadFile(filepath.Join(account, "ca.crt"))
	roots := x509.NewCertPool()
	if err != nil || !roots.AppendCertsFromPEM(ca) {
		return nil, errors.New("Kubernetes service account CA unavailable")
	}
	c := client(roots)
	return func(ctx context.Context) ([]catalog.DiscoveredShortcut, error) {
		// Projected service account tokens rotate while the pod is running.
		data, err := os.ReadFile(filepath.Join(account, "token"))
		token := strings.TrimSpace(string(data))
		if err != nil || token == "" {
			return nil, errors.New("Kubernetes service account token unavailable")
		}
		ctx, cancel := context.WithTimeout(ctx, 30*time.Second)
		defer cancel()
		var out []catalog.DiscoveredShortcut
		for _, ns := range namespaces {
			for _, resource := range resources {
				items, err := listRoutes(ctx, c, token, base, ns, resource)
				if err != nil {
					return nil, fmt.Errorf("listing %s: %w", resource, err)
				}
				out = append(out, items...)
			}
		}
		return out, nil
	}, nil
}

func listRoutes(ctx context.Context, c *http.Client, token, base, ns, resource string) ([]catalog.DiscoveredShortcut, error) {
	const prefix = "waystone.bochlab.dev/"
	path := base + groups[resource] + "/namespaces/" + ns + "/" + resource + "?limit=100"
	var out []catalog.DiscoveredShortcut
	next := path
	for range 100 {
		var list struct {
			Metadata struct{ Continue string }
			Items    []route
		}
		if err := getList(ctx, c, next, token, &list); err != nil {
			return nil, err
		}
		if list.Items == nil {
			return nil, invalidList
		}
		for _, item := range list.Items {
			if item.Metadata.Name == "" || (item.Metadata.Namespace != "" && item.Metadata.Namespace != ns) {
				return nil, invalidList
			}
			labels := item.Metadata.Annotations
			if _, ok := labels[prefix+"keyword"]; ok {
				key := resource + "/" + ns + "/" + item.Metadata.Name
				link := candidate(key, labels, prefix, "gethomepage.dev/", item.infer(resource))
				link.Identifier = key
				out = append(out, link)
			}
		}
		if list.Metadata.Continue == "" {
			return out, nil
		}
		next = path + "&continue=" + url.QueryEscape(list.Metadata.Continue)
	}
	return nil, invalidList
}

type route struct {
	Metadata struct {
		Name, Namespace string
		Annotations     map[string]string
	}
	Spec struct {
		Hostnames []string
		Rules     []struct {
			Host string
			HTTP struct {
				Paths []struct{ Path string }
			}
			Matches []struct {
				Path                 struct{ Type, Value string }
				Method               string
				Headers, QueryParams []struct{}
			}
		}
		Routes []struct{ Match string }
	}
}

// Only infer a URL when the hostname and root path are unambiguous.
func (r route) infer(resource string) string {
	rules := r.Spec.Rules
	switch resource {
	case "ingresses":
		if len(rules) == 1 {
			for _, p := range rules[0].HTTP.Paths {
				if p.Path != "" && p.Path != "/" {
					return ""
				}
			}
			return hostURL(rules[0].Host)
		}
	case "httproutes":
		if len(r.Spec.Hostnames) == 1 {
			for _, rule := range rules {
				for _, m := range rule.Matches {
					if m.Path.Type == "RegularExpression" || (m.Path.Value != "" && m.Path.Value != "/") ||
						(m.Method != "" && m.Method != "GET") || len(m.Headers)+len(m.QueryParams) > 0 {
						return ""
					}
				}
			}
			return hostURL(r.Spec.Hostnames[0])
		}
	case "ingressroutes":
		if len(r.Spec.Routes) == 1 {
			return traefikURL(r.Spec.Routes[0].Match)
		}
	}
	return ""
}
