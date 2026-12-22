package discovery

import (
	"context"
	"errors"
	"net/url"
	"strconv"
	"strings"

	"github.com/bochlab/waystone/internal/catalog"
)

// Docker reads running containers from a restricted list-only proxy.
func Docker(endpoint string) (func(context.Context) ([]catalog.DiscoveredShortcut, error), error) {
	u, err := url.Parse(endpoint)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Hostname() == "" || u.User != nil ||
		strings.ContainsAny(endpoint, "?#*") || (u.Path != "" && u.Path != "/") {
		return nil, errors.New("Docker discovery requires an HTTP or HTTPS proxy origin")
	}
	if port := u.Port(); port != "" {
		if n, err := strconv.ParseUint(port, 10, 16); err != nil || n == 0 {
			return nil, errors.New("invalid Docker discovery proxy port")
		}
	}
	c := client(nil)
	list := u.Scheme + "://" + u.Host + "/containers/json?filters=" + url.QueryEscape(`{"label":["waystone.keyword"]}`)
	return func(ctx context.Context) ([]catalog.DiscoveredShortcut, error) {
		var containers []struct {
			Names  []string
			State  string
			Labels map[string]string
		}
		if err := getList(ctx, c, list, "", &containers); err != nil {
			return nil, err
		}
		if containers == nil {
			return nil, invalidList
		}
		var out []catalog.DiscoveredShortcut
		seen := make(map[string]catalog.Shortcut)
		for _, container := range containers {
			if len(container.Names) == 0 || strings.Trim(container.Names[0], "/ ") == "" {
				return nil, invalidList
			}
			labels := container.Labels
			if _, ok := labels["waystone.keyword"]; !ok || (container.State != "" && container.State != "running") {
				continue
			}
			key := "container/" + strings.TrimPrefix(container.Names[0], "/")
			project, service := labels["com.docker.compose.project"], labels["com.docker.compose.service"]
			if project != "" && service != "" && !strings.ContainsAny(project+service, "/") {
				key = "compose/" + project + "/" + service
			}
			item := candidate(key, labels, "waystone.", "homepage.", dockerURL(labels))
			item.Identifier = strings.TrimPrefix(container.Names[0], "/")
			// Identical Compose replicas describe one shortcut. Report disagreements as conflicts.
			s := item.Shortcut
			if prev, ok := seen[key]; ok && prev.Keyword == s.Keyword && prev.Name == s.Name && prev.URL == s.URL && prev.Category == s.Category {
				continue
			}
			seen[key] = s
			out = append(out, item)
		}
		return out, nil
	}, nil
}

func dockerURL(labels map[string]string) string {
	var rule string
	for name, value := range labels {
		name = strings.ToLower(name)
		if name == "traefik.enable" && strings.EqualFold(value, "false") {
			return ""
		}
		if strings.HasPrefix(name, "traefik.http.routers.") && strings.HasSuffix(name, ".rule") {
			if rule != "" || value == "" {
				return ""
			}
			rule = value
		}
	}
	return traefikURL(rule)
}
