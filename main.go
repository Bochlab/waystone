package main

import (
	"bytes"
	"context"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"net"
	"net/http"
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
	"golang.org/x/term"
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
		addr = "127.0.0.1:8080"
	}
	dir := os.Getenv("WAYSTONE_DATA")
	if dir == "" {
		dir = "data"
	}
	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "healthcheck":
			return healthcheck(addr)
		case "version":
			fmt.Println(version)
			return nil
		case "recover-owner":
			if len(os.Args) == 2 {
				return recoverOwner(dir)
			}
		case "backup":
			if len(os.Args) == 3 {
				return backup(dir, os.Args[2])
			}
		}
		return errors.New("usage: waystone [healthcheck|version|recover-owner|backup FILE|backup -]")
	}
	base := strings.TrimSuffix(os.Getenv("WAYSTONE_BASE_URL"), "/")
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	db, err := catalog.Open(ctx, dir, os.Getenv("WAYSTONE_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	accounts, err := auth.New(ctx, db.Read, db.Write, base)
	if err != nil {
		return err
	}
	defer accounts.WaitForRenewals()
	assets, err := fs.Sub(frontend, "web/dist")
	if err != nil {
		return err
	}
	store := catalog.NewStore(db)
	defer store.WaitForVisits()
	syncer, err := discovery.New(ctx, store)
	if err != nil {
		return err
	}
	handler, err := server.New(accounts, store, assets, syncer, server.Config{
		BaseURL: base, AllowedHosts: os.Getenv("WAYSTONE_ALLOWED_HOSTS"),
		Version: version, MCP: os.Getenv("WAYSTONE_MCP") == "true", Metrics: os.Getenv("WAYSTONE_METRICS") == "true",
	})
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

func backup(dir, file string) error {
	if os.Getenv("WAYSTONE_DATABASE_URL") != "" {
		return errors.New("this installation uses PostgreSQL, back it up with pg_dump, see https://waystone.bochlab.dev/docs/backup/#postgresql")
	}
	piped := file == "-"
	if piped && term.IsTerminal(int(os.Stdout.Fd())) {
		return errors.New("use waystone backup FILE with a new filename or see https://waystone.bochlab.dev/docs/backup/ for container backups")
	}
	ctx, cancel := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer cancel()
	if piped {
		// The default is to exit at once on a closed pipe. Get an error instead
		// and clean up. A second Ctrl+C ends a write that nobody reads.
		signal.Ignore(syscall.SIGPIPE)
		context.AfterFunc(ctx, cancel)
		size, err := catalog.WriteBackup(ctx, dir, os.Stdout)
		if err == nil {
			err = flush(os.Stdout)
		}
		if err != nil {
			return fmt.Errorf("backup failed: %w", err)
		}
		fmt.Fprintf(os.Stderr, "Sent a complete copy of the database in %s: %d bytes. Check that your file has the same size.\nKeep it private. Save your configuration and secrets separately.\n", dir, size)
		return nil
	}
	if err := catalog.Backup(ctx, dir, file); err != nil {
		return fmt.Errorf("backup failed: %w", err)
	}
	fmt.Fprintf(os.Stderr, "Saved a complete copy of the database in %s to %s.\nKeep it private. Save your configuration and secrets separately.\n", dir, file)
	return nil
}

// flush reports a full disk that a network file system only notices at the end.
// A pipe has nothing to flush.
func flush(out *os.File) error {
	info, err := out.Stat()
	if err != nil || !info.Mode().IsRegular() {
		return err
	}
	if err := out.Sync(); err != nil {
		return fmt.Errorf("the output is incomplete, delete it: %w", err)
	}
	return nil
}

func recoverOwner(dir string) error {
	fd := int(os.Stdin.Fd())
	if !term.IsTerminal(fd) {
		return errors.New("use a private interactive terminal for owner recovery")
	}
	ctx := context.Background()
	db, err := catalog.OpenExisting(ctx, dir, os.Getenv("WAYSTONE_DATABASE_URL"))
	if err != nil {
		return err
	}
	defer db.Close()
	fmt.Fprintln(os.Stderr, "This resets the local owner's password and revokes all owner sessions and API tokens. Other accounts and shortcuts are unchanged.")
	fmt.Fprint(os.Stderr, "New password (at least 12 characters): ")
	password, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	defer clear(password)
	fmt.Fprint(os.Stderr, "Repeat password to confirm reset and revocation: ")
	confirm, err := term.ReadPassword(fd)
	fmt.Fprintln(os.Stderr)
	if err != nil {
		return err
	}
	defer clear(confirm)
	if !bytes.Equal(password, confirm) {
		return errors.New("passwords do not match")
	}
	if err = auth.RecoverOwner(ctx, db.Write, string(password)); err != nil {
		return err
	}
	fmt.Fprintln(os.Stderr, "Owner password reset. Sign in again and replace any needed owner tokens.")
	return nil
}
