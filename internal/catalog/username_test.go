package catalog

import (
	"database/sql"
	"strings"
	"testing"

	"github.com/bochlab/waystone/internal/testdb"
)

func TestLocalUsernameMigration(t *testing.T) {
	for _, driver := range []string{"sqlite", "pgx"} {
		t.Run(driver, func(t *testing.T) {
			dsn := ":memory:"
			if driver == "pgx" {
				dsn = testdb.Postgres(t)
			}
			db, err := sql.Open(driver, dsn)
			check(t, err)
			defer db.Close()
			exec := func(q string) {
				t.Helper()
				_, err := db.Exec(q)
				check(t, err)
			}
			for _, steps := range migrations[:2] {
				for _, stmt := range steps {
					exec(stmt)
				}
			}
			exec("CREATE TABLE schema_versions (version INTEGER PRIMARY KEY)")
			exec("INSERT INTO schema_versions VALUES (1),(2)")
			// Simulate two names accepted by the old Turkish index even on
			// test databases that already consider them equal.
			exec("DROP INDEX local_username")
			exec("CREATE UNIQUE INDEX local_username ON users (username) WHERE password_hash IS NOT NULL")
			exec(`INSERT INTO users(id, username, admin, password_hash) VALUES
				('one','INDIGO',TRUE,'first'),('two','indigo',FALSE,'second'),('sso','indigo',FALSE,NULL)`)
			if err := migrate(t.Context(), db); err == nil || !strings.Contains(err.Error(), "local usernames") {
				t.Fatalf("expected an actionable conflict, got %v", err)
			}
			exec("UPDATE users SET username='other' WHERE id='two'")
			check(t, migrate(t.Context(), db))
			if _, err = db.Exec("UPDATE users SET username='indigo' WHERE id='two'"); !uniqueViolation(err) {
				t.Fatalf("migration lost an account or failed to enforce uniqueness: %v", err)
			}
		})
	}
}
