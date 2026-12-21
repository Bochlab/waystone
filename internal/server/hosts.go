package server

import (
	"errors"
	"net/http"
	"net/netip"
	"net/url"
	"regexp"
	"strconv"
	"strings"
)

type hostSet map[string]bool

var dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)

func (hosts hostSet) add(name string) bool {
	name = strings.ToLower(strings.TrimSuffix(name, "."))
	if ip, err := netip.ParseAddr(name); err == nil {
		return ip.Zone() == ""
	}
	if len(name) > 253 || name == "" {
		return false
	}
	for part := range strings.SplitSeq(name, ".") {
		if !dnsLabel.MatchString(part) {
			return false
		}
	}
	hosts[name] = true
	return true
}

func allowedHosts(base, aliases string) (hostSet, error) {
	hosts := hostSet{"localhost": true}
	if base != "" {
		u, err := url.Parse(base)
		if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.User != nil ||
			u.Path != "" || strings.ContainsAny(base, "?#") || !hosts.add(hostname(u.Host)) {
			return nil, errors.New("WAYSTONE_BASE_URL must be an HTTP or HTTPS origin")
		}
	}
	if aliases != "" {
		for name := range strings.SplitSeq(aliases, ",") {
			if !hosts.add(strings.TrimSpace(name)) {
				return nil, errors.New("WAYSTONE_ALLOWED_HOSTS requires comma-separated hostnames without schemes, wildcards or ports")
			}
		}
	}
	return hosts, nil
}

func hostname(authority string) string {
	u := &url.URL{Host: authority}
	if port := u.Port(); port != "" {
		if _, err := strconv.ParseUint(port, 10, 16); err != nil {
			return ""
		}
	}
	return strings.TrimSuffix(strings.ToLower(u.Hostname()), ".")
}

// A browser can send a same-origin request to a hostname whose DNS answer changed.
// Check the Host received by Waystone, independent of forwarded headers or session state.
func (hosts hostSet) check(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		name := hostname(r.Host)
		if !hosts[name] {
			if ip, err := netip.ParseAddr(name); err != nil || ip.Zone() != "" {
				http.Error(w, "Unknown host. Configure WAYSTONE_BASE_URL or WAYSTONE_ALLOWED_HOSTS.", http.StatusMisdirectedRequest)
				return
			}
		}
		next.ServeHTTP(w, r)
	})
}
