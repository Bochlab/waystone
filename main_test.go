package main

import (
	"bytes"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"syscall"
	"testing"
	"time"

	"github.com/bochlab/waystone/internal/catalog"
)

// The backup tests start this binary as Waystone, because signals and closed
// pipes only behave as in production in a process of their own.
func TestMain(m *testing.M) {
	if os.Getenv("WAYSTONE_TEST_COMMAND") != "" {
		main()
		return
	}
	os.Exit(m.Run())
}

func TestBackupToStandardOutput(t *testing.T) {
	dir := t.TempDir()
	db, err := catalog.Open(t.Context(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	// Leave the database open, as a running server does. A pipe holds less than 1 MiB.
	defer db.Close()
	if _, err := db.Write.Exec(`CREATE TABLE filler (data BLOB); INSERT INTO filler VALUES (randomblob(1048576))`); err != nil {
		t.Fatal(err)
	}
	command := func(target, dsn string) (*exec.Cmd, *bytes.Buffer) {
		cmd := exec.Command(os.Args[0], "backup", target)
		cmd.Env = append(os.Environ(), "WAYSTONE_TEST_COMMAND=1", "WAYSTONE_DATA="+dir, "WAYSTONE_DATABASE_URL="+dsn)
		var messages bytes.Buffer
		cmd.Stderr = &messages
		return cmd, &messages
	}
	clean := func(t *testing.T) {
		t.Helper()
		if left, _ := filepath.Glob(filepath.Join(dir, "*.partial")); len(left) > 0 {
			t.Errorf("left a temporary copy behind: %v", left)
		}
	}
	refused := func(t *testing.T, err error, messages *bytes.Buffer, want string) {
		t.Helper()
		if err == nil || !strings.Contains(messages.String(), want) {
			t.Errorf("got %v, want an error with %q: %s", err, want, messages)
		}
		clean(t)
	}
	open := func(t *testing.T, path string) *os.File {
		t.Helper()
		f, err := os.OpenFile(path, os.O_RDWR, 0)
		if err != nil {
			t.Fatal(err)
		}
		t.Cleanup(func() { f.Close() })
		return f
	}

	t.Run("same as a file", func(t *testing.T) {
		cmd, messages := command("-", "")
		piped, err := cmd.Output()
		if err != nil {
			t.Fatalf("%v: %s", err, messages)
		}
		file := filepath.Join(t.TempDir(), "copy.db")
		if err := catalog.Backup(t.Context(), dir, file); err != nil {
			t.Fatal(err)
		}
		if saved, err := os.ReadFile(file); err != nil || !bytes.Equal(saved, piped) {
			t.Errorf("the piped copy differs from the file: %d and %d bytes, %v", len(piped), len(saved), err)
		}
		if !strings.Contains(messages.String(), "complete copy") {
			t.Errorf("no confirmation: %s", messages)
		}
		clean(t)
	})
	t.Run("closed pipe", func(t *testing.T) {
		cmd, messages := command("-", "")
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		_, err = io.ReadFull(out, make([]byte, 16))
		out.Close()
		if err != nil {
			t.Fatal(err)
		}
		refused(t, cmd.Wait(), messages, "incomplete")
	})
	t.Run("PostgreSQL", func(t *testing.T) {
		for _, target := range []string{"-", filepath.Join(t.TempDir(), "copy.db")} {
			cmd, messages := command(target, "postgres://db.example.com/waystone")
			out, err := cmd.Output()
			refused(t, err, messages, "pg_dump")
			if len(out) > 0 {
				t.Errorf("wrote %d bytes", len(out))
			}
		}
	})
	if runtime.GOOS == "windows" {
		return
	}
	t.Run("interrupted", func(t *testing.T) {
		cmd, messages := command("-", "")
		out, err := cmd.StdoutPipe()
		if err != nil {
			t.Fatal(err)
		}
		if err := cmd.Start(); err != nil {
			t.Fatal(err)
		}
		// The first bytes arrive when the copy is ready and the pipe is about to fill up.
		if _, err := io.ReadFull(out, make([]byte, 16)); err != nil {
			t.Fatal(err)
		}
		if err := cmd.Process.Signal(syscall.SIGTERM); err != nil {
			t.Fatal(err)
		}
		// Even while nobody reads, no copy of the password hashes has a name.
		clean(t)
		// Read slowly, so that a busy machine handles the signal before the end of the copy.
		for buffer := make([]byte, 4096); err == nil; time.Sleep(10 * time.Millisecond) {
			_, err = out.Read(buffer)
		}
		refused(t, cmd.Wait(), messages, "incomplete")
	})
	if runtime.GOOS != "linux" {
		return
	}
	t.Run("full disk", func(t *testing.T) {
		cmd, messages := command("-", "")
		cmd.Stdout = open(t, "/dev/full")
		refused(t, cmd.Run(), messages, "no space left")
	})
	t.Run("terminal", func(t *testing.T) {
		cmd, messages := command("-", "")
		cmd.Stdout = open(t, "/dev/ptmx")
		refused(t, cmd.Run(), messages, "> waystone-backup.db")
	})
}
