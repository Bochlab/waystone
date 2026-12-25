package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
)

// Backup writes a consistent copy of the SQLite database in dir to file, also
// while Waystone is running. It never replaces a file. Until the copy is complete
// it has a name ending in .partial, and a failed or cancelled backup removes it.
func Backup(ctx context.Context, dir, file string) error {
	source, err := databaseFile(dir)
	if err != nil {
		return err
	}
	file, err = filepath.Abs(file)
	if err != nil {
		return err
	}
	exists := fmt.Errorf("%s already exists, choose another name", file)
	if _, err := os.Lstat(file); err == nil {
		return exists
	} else if !errors.Is(err, fs.ErrNotExist) {
		return err
	}
	partial, err := copyDatabase(ctx, source, filepath.Dir(file), filepath.Base(file))
	if err != nil {
		return err
	}
	defer os.Remove(partial.Name())
	defer partial.Close()
	if err := partial.Sync(); err != nil {
		return err
	}
	if err := partial.Close(); err != nil {
		return err
	}
	// Reserve the final name first. Rename alone would replace a file that
	// appeared in the meantime. Not every file system supports hard links.
	reserved, err := os.OpenFile(file, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
	if errors.Is(err, fs.ErrExist) {
		return exists
	}
	if err != nil {
		return err
	}
	reserved.Close()
	if err := os.Rename(partial.Name(), file); err != nil {
		os.Remove(file)
		return err
	}
	return nil
}

// WriteBackup sends the same copy to out and returns its size. The temporary file
// goes in dir, because a container can write nowhere else.
func WriteBackup(ctx context.Context, dir string, out io.Writer) (int64, error) {
	source, err := databaseFile(dir)
	if err != nil {
		return 0, err
	}
	partial, err := copyDatabase(ctx, source, filepath.Dir(source), "backup")
	if err != nil {
		return 0, err
	}
	defer os.Remove(partial.Name())
	defer partial.Close()
	info, err := partial.Stat()
	if err != nil {
		return 0, err
	}
	// Outside Windows the open file stays readable without its name. Then even a
	// killed process leaves no copy of the password hashes behind.
	os.Remove(partial.Name())
	sent, err := io.Copy(out, contextReader{ctx, partial})
	if err != nil {
		return sent, fmt.Errorf("the output is incomplete, delete it: %w", err)
	}
	if sent != info.Size() {
		return sent, errors.New("the output is incomplete, delete it: the temporary copy changed size")
	}
	return sent, nil
}

type contextReader struct {
	ctx context.Context
	io.Reader
}

func (r contextReader) Read(p []byte) (int, error) {
	if err := r.ctx.Err(); err != nil {
		return 0, err
	}
	return r.Reader.Read(p)
}

func databaseFile(dir string) (string, error) {
	source, err := filepath.Abs(filepath.Join(dir, "waystone.db"))
	if err != nil {
		return "", err
	}
	if info, err := os.Stat(source); err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("no Waystone database at %s, check WAYSTONE_DATA", source)
	}
	return source, nil
}

// copyDatabase makes the copy in a new file in folder. The caller removes it.
func copyDatabase(ctx context.Context, source, folder, name string) (*os.File, error) {
	// CreateTemp opens the file for its owner only. It holds password hashes and
	// sessions. SQLite accepts an empty file as the target and keeps its mode.
	partial, err := os.CreateTemp(folder, name+".*.partial")
	if err != nil {
		return nil, err
	}
	if err := vacuumInto(ctx, source, partial.Name()); err != nil {
		partial.Close()
		os.Remove(partial.Name())
		return nil, err
	}
	return partial, nil
}

func vacuumInto(ctx context.Context, source, target string) error {
	// VACUUM INTO only reads the source. Open it for writing anyway, because a
	// read-only connection leaves -wal and -shm files behind if Waystone is stopped.
	db, err := sql.Open("sqlite", sqliteURL(source)+"?mode=rw&_busy_timeout=5000")
	if err != nil {
		return err
	}
	defer db.Close()
	var version int
	if err := db.QueryRowContext(ctx, "SELECT MAX(version) FROM schema_versions").Scan(&version); err != nil {
		return fmt.Errorf("cannot read %s as a Waystone database: %w", source, err)
	}
	if _, err := db.ExecContext(ctx, "VACUUM INTO $1", target); err != nil {
		return fmt.Errorf("copy the database: %w", err)
	}
	return nil
}
