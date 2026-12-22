package auth

import (
	"errors"
	"net/http"
	"net/netip"
	"slices"
	"strings"
	"sync"
	"time"

	"golang.org/x/time/rate"

	"github.com/bochlab/waystone/internal/httpjson"
)

type trustedProxies []netip.Prefix

func parseProxies(raw string) (trustedProxies, error) {
	if raw == "" {
		return nil, nil
	}
	var proxies trustedProxies
	for cidr := range strings.SplitSeq(raw, ",") {
		prefix, err := netip.ParsePrefix(strings.TrimSpace(cidr))
		if err != nil {
			return nil, errors.New("WAYSTONE_TRUSTED_PROXIES requires comma-separated IP networks in CIDR notation")
		}
		proxies = append(proxies, prefix)
	}
	return proxies, nil
}

func (p trustedProxies) contains(addr netip.Addr) bool {
	return slices.ContainsFunc(p, func(prefix netip.Prefix) bool { return prefix.Contains(addr) })
}

// Group IPv6 privacy addresses only after resolving the trusted proxy chain.
func clientKey(addr netip.Addr) string {
	if addr.Is6() {
		return netip.PrefixFrom(addr, 64).Masked().String()
	}
	return addr.String()
}

func (p trustedProxies) client(r *http.Request) string {
	peer, err := netip.ParseAddrPort(r.RemoteAddr)
	if err != nil {
		return ""
	}
	addr := peer.Addr().Unmap()
	// Each trusted proxy is responsible for appending its direct peer. Stop
	// before considering any addresses supplied by an untrusted client.
	for _, line := range slices.Backward(r.Header.Values("X-Forwarded-For")) {
		for {
			if !p.contains(addr) {
				return clientKey(addr)
			}
			i := strings.LastIndexByte(line, ',')
			hop, err := netip.ParseAddr(strings.TrimSpace(line[i+1:]))
			if err != nil || hop.Zone() != "" {
				return clientKey(peer.Addr().Unmap())
			}
			addr = hop.Unmap()
			if i < 0 {
				break
			}
			line = line[:i]
		}
	}
	return clientKey(addr)
}

// Each operation has its own buckets. Expire fully replenished buckets lazily
// and share a reserve for new keys at capacity. Active limits stay in effect.
const maxBuckets = 2048

type throttle struct {
	mu        sync.Mutex
	buckets   map[string]*rate.Limiter
	reserve   *rate.Limiter
	nextSweep time.Time
}

func newThrottle(perSecond rate.Limit, burst int) *throttle {
	return &throttle{buckets: make(map[string]*rate.Limiter), reserve: rate.NewLimiter(perSecond, burst)}
}

func (t *throttle) allow(key string, now time.Time) bool {
	t.mu.Lock()
	defer t.mu.Unlock()
	if !now.Before(t.nextSweep) {
		for k, bucket := range t.buckets {
			if bucket.TokensAt(now) >= float64(bucket.Burst()) {
				delete(t.buckets, k)
			}
		}
		t.nextSweep = now.Add(time.Minute)
	}
	bucket := t.buckets[key]
	if bucket == nil {
		if len(t.buckets) == maxBuckets {
			return t.reserve.AllowN(now, 1)
		}
		bucket = rate.NewLimiter(t.reserve.Limit(), t.reserve.Burst())
		t.buckets[key] = bucket
	}
	return bucket.AllowN(now, 1)
}

func retryLater(w http.ResponseWriter, seconds string) {
	w.Header().Set("Retry-After", seconds)
	httpjson.Error(w, 429, "Too many requests. Try again in a moment.")
}

type accountHandler func(http.ResponseWriter, *http.Request, Session)

func perAccount(next accountHandler) accountHandler {
	limits := newThrottle(1, 12)
	return func(w http.ResponseWriter, r *http.Request, session Session) {
		if !limits.allow(session.User.ID, time.Now()) {
			retryLater(w, "2")
			return
		}
		next(w, r, session)
	}
}

// Only hold the two global Argon2 slots during actual password work.
func (s *Service) beginHash(w http.ResponseWriter) bool {
	select {
	case s.hashes <- struct{}{}:
		return true
	default:
		retryLater(w, "2")
		return false
	}
}

func (s *Service) endHash() { <-s.hashes }
