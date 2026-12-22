// Package discovery synchronizes opt-in route and container metadata with shared shortcuts.
package discovery

import (
	"cmp"
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"strings"
	"sync"
	"time"

	"github.com/bochlab/waystone/internal/catalog"
)

type Status struct {
	Source string `json:"source"`
	State  string `json:"status"`
	Count  int    `json:"count"`
	catalog.DiscoveryReport
	LastSync time.Time `json:"lastSync,omitzero"`
}

type source struct {
	status Status
	list   func(context.Context) ([]catalog.DiscoveredShortcut, error)
}

type Service struct {
	store   catalog.Store
	mu      sync.Mutex
	sources []source
}

func New(ctx context.Context, store catalog.Store) (*Service, error) {
	namespaces := os.Getenv("WAYSTONE_KUBERNETES_NAMESPACES")
	resources := os.Getenv("WAYSTONE_KUBERNETES_RESOURCES")
	proxy := os.Getenv("WAYSTONE_DOCKER_URL")
	kube := source{status: Status{Source: "kubernetes", State: "pending"}}
	docker := source{status: Status{Source: "docker", State: "pending"}}
	var err error
	if namespaces != "" || resources != "" {
		kube.list, err = Kubernetes(split(namespaces), split(cmp.Or(resources, "ingresses")))
		if err != nil {
			return nil, err
		}
	}
	if proxy != "" {
		docker.list, err = Docker(proxy)
		if err != nil {
			return nil, err
		}
	}
	s := &Service{store: store}
	for _, src := range []source{kube, docker} {
		if src.list != nil {
			src.status.Count, err = store.DiscoveredCount(ctx, src.status.Source)
			if err != nil {
				return nil, fmt.Errorf("counting %s shortcuts: %w", src.status.Source, err)
			}
			s.sources = append(s.sources, src)
			continue
		}
		// Retire disabled sources before accepting requests. Unavailable sources keep their last snapshot.
		if _, err := store.SyncDiscovered(ctx, src.status.Source, nil); err != nil {
			return nil, fmt.Errorf("retiring %s shortcuts: %w", src.status.Source, err)
		}
	}
	return s, nil
}

func split(value string) []string {
	parts := strings.Split(value, ",")
	for i := range parts {
		parts[i] = strings.TrimSpace(parts[i])
	}
	return parts
}

func (s *Service) Status(details bool) []Status {
	s.mu.Lock()
	defer s.mu.Unlock()
	out := make([]Status, len(s.sources))
	for i := range s.sources {
		out[i] = s.sources[i].status
		if !details {
			out[i].Details = nil
		}
	}
	return out
}

// Run polls once at startup and then once a minute, with a single writer.
func (s *Service) Run(ctx context.Context) {
	if len(s.sources) == 0 {
		return
	}
	ticker := time.NewTicker(time.Minute)
	defer ticker.Stop()
	for {
		for i := range s.sources {
			s.sync(ctx, &s.sources[i])
		}
		select {
		case <-ctx.Done():
			return
		case <-ticker.C:
		}
	}
}

func (s *Service) sync(ctx context.Context, src *source) {
	items, err := src.list(ctx)
	var report catalog.DiscoveryReport
	if err == nil {
		report, err = s.store.SyncDiscovered(ctx, src.status.Source, items)
		if err != nil {
			err = errors.New("could not save the discovered shortcuts")
		}
	}
	if ctx.Err() != nil {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if err != nil {
		if src.status.State != "error" {
			slog.Warn("Discovery failed, keeping previous shortcuts", "source", src.status.Source, "error", err)
		}
		src.status.State = "error"
		return
	}
	src.status.State = "ok"
	src.status.Count = len(items) - report.Skipped
	src.status.DiscoveryReport = report
	src.status.LastSync = time.Now().UTC()
}
