package catalog

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestNewDatabaseIsPrivate(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("Windows has no file modes")
	}
	dir := t.TempDir()
	if err := os.Chmod(dir, 0755); err != nil { // A folder someone made beforehand.
		t.Fatal(err)
	}
	db, err := Open(t.Context(), dir, "")
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()
	for _, name := range []string{"waystone.db", "waystone.db-wal", "waystone.db-shm"} {
		if info, err := os.Stat(filepath.Join(dir, name)); err != nil || info.Mode().Perm() != 0600 {
			t.Fatal(name, info, err)
		}
	}
}
