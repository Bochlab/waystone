package main

import (
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/signal"
	"strings"
	"sync"
	"syscall"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/bochlab/waystone/internal/catalog"
	"github.com/bochlab/waystone/internal/discovery"
	"github.com/bochlab/waystone/internal/server"
)

//go:embed web/dist
var frontend embed.FS

var version = "dev"

func main() {
	if err := run(); err != nil {
		slog.Error("Waystone stopped", "error", err)
		os.Exit(1)
	}
}

func run() error {
	addr := os.Getenv("WAYSTONE_ADDR")
	if addr == "" {
		addr = ":8080"
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "healthcheck":
			return healthcheck(addr)
		case "version":
			fmt.Println(version)
			return nil
		default:
			return errors.New("usage: waystone [healthcheck|version]")
		}
	}
	base := strings.TrimSuffix(os.Getenv("WAYSTONE_BASE_URL"), "/")
	if base != "" {
		u, err := url.Parse(base)
		if err != nil || u.Hostname() == "" || u.User != nil || u.Path != "" || u.RawQuery != "" || u.Fragment != "" || (u.Scheme != "http" && u.Scheme != "https") {
			return errors.New("WAYSTONE_BASE_URL must be an HTTP or HTTPS origin")
		}
	}
	dir := os.Getenv("WAYSTONE_DATA")
	if dir == "" {
		dir = "data"
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, err := catalog.Open(ctx, dir, os.Getenv("WAYSTONE_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	accounts, err := auth.New(ctx, db, base)
	if err != nil {
		return err
	}
	assets, err := fs.Sub(frontend, "web/dist")
	if err != nil {
		return err
	}
	store := catalog.Store{DB: db}
	syncer, err := discovery.New(ctx, store)
	if err != nil {
		return err
	}
	handler, err := server.New(accounts, store, assets, version, os.Getenv("WAYSTONE_MCP") == "true", syncer)
	if err != nil {
		return err
	}
	srv := http.Server{Addr: addr, Handler: handler, ReadHeaderTimeout: 5 * time.Second, ReadTimeout: 30 * time.Second, WriteTimeout: 60 * time.Second, IdleTimeout: 90 * time.Second}
	stopped := make(chan error, 1)
	var background sync.WaitGroup
	background.Go(func() { syncer.Run(ctx) })
	defer func() {
		cancel()
		background.Wait()
	}()
	go func() { stopped <- srv.ListenAndServe() }()
	slog.Info("Waystone", "version", version)
	select {
	case err := <-stopped:
		return err
	case <-ctx.Done():
		shutdown, stop := context.WithTimeout(context.Background(), 15*time.Second)
		defer stop()
		return srv.Shutdown(shutdown)
	}
}

func healthcheck(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return err
	}
	if host == "" || host == "0.0.0.0" {
		host = "127.0.0.1"
	} else if host == "::" {
		host = "::1"
	}
	client := http.Client{Timeout: 4 * time.Second}
	resp, err := client.Get("http://" + net.JoinHostPort(host, port) + "/readyz")
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode != 200 {
		return errors.New(resp.Status)
	}
	return nil
}
