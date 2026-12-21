// Package testdb isolates PostgreSQL integration tests by schema.
package testdb

import (
	"crypto/rand"
	"database/sql"
	"net/url"
	"os"
	"testing"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Postgres(t testing.TB) string {
	t.Helper()
	dsn := os.Getenv("WAYSTONE_TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("WAYSTONE_TEST_DATABASE_URL is unset")
	}
	u, err := url.Parse(dsn)
	if err != nil {
		t.Fatal("invalid test database URL")
	}
	db, err := sql.Open("pgx", dsn)
	if err != nil {
		t.Fatal("opening test database failed")
	}
	schema := "waystone_" + rand.Text()
	if _, err = db.Exec("CREATE SCHEMA " + schema); err != nil {
		db.Close()
		t.Fatal(err)
	}
	t.Cleanup(func() {
		defer db.Close()
		if _, err := db.Exec("DROP SCHEMA " + schema + " CASCADE"); err != nil {
			t.Error(err)
		}
	})
	q := u.Query()
	q.Set("search_path", schema)
	u.RawQuery = q.Encode()
	return u.String()
}
