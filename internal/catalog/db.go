package catalog

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/bochlab/waystone/internal/auth"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/stdlib"
	"modernc.org/sqlite"
	sqlite3 "modernc.org/sqlite/lib"
)

// A version is committed together with its DDL. Append migrations in order.
var migrations = [][]string{
	append(auth.Schema,
		`CREATE TABLE providers (
   id TEXT PRIMARY KEY, key TEXT NOT NULL UNIQUE, name TEXT NOT NULL,
   template TEXT NOT NULL, enabled BOOLEAN NOT NULL, uses BIGINT NOT NULL DEFAULT 0
 )`,
		`INSERT INTO providers (id,key,name,template,enabled) VALUES ('go','go','Waystone','',TRUE)`,
		`CREATE TABLE shortcuts (
   id TEXT PRIMARY KEY, provider TEXT NOT NULL REFERENCES providers(key) ON UPDATE CASCADE,
   owner TEXT REFERENCES users(id) ON DELETE CASCADE,
   keyword TEXT NOT NULL, name TEXT NOT NULL, url TEXT NOT NULL, aliases TEXT NOT NULL,
   category TEXT NOT NULL, tags TEXT NOT NULL, uses BIGINT NOT NULL DEFAULT 0
 )`,
		`CREATE INDEX shortcuts_provider ON shortcuts(provider)`,
		`CREATE TABLE keywords (
   provider TEXT NOT NULL REFERENCES providers(key) ON UPDATE CASCADE,
   keyword TEXT NOT NULL, scope TEXT NOT NULL,
   shortcut TEXT NOT NULL REFERENCES shortcuts(id) ON DELETE CASCADE,
   PRIMARY KEY(provider,keyword,scope)
 )`,
		`CREATE INDEX keywords_shortcut ON keywords(shortcut)`,
		`CREATE TABLE favorites (
   user_id TEXT NOT NULL REFERENCES users(id) ON DELETE CASCADE,
   shortcut TEXT NOT NULL REFERENCES shortcuts(id) ON DELETE CASCADE,
   PRIMARY KEY(user_id,shortcut)
 )`),
	{
		`ALTER TABLE shortcuts ADD COLUMN source TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE shortcuts ADD COLUMN source_key TEXT`,
		`ALTER TABLE shortcuts ADD COLUMN stale BOOLEAN NOT NULL DEFAULT FALSE`,
		`CREATE UNIQUE INDEX shortcuts_source ON shortcuts(source,source_key)`,
	},
	{`CREATE INDEX shortcuts_owner ON shortcuts(owner)`},
	auth.UsernameMigration,
	auth.SuspensionMigration,
	{
		`CREATE INDEX shortcuts_directory ON shortcuts(provider,keyword,(owner IS NULL),id)`,
		`DROP INDEX shortcuts_provider`,
	},
	{
		`ALTER TABLE providers ADD COLUMN import_locked BOOLEAN NOT NULL DEFAULT FALSE`,
		`UPDATE providers SET import_locked=TRUE WHERE id='go' AND uses>0`,
	},
	{
		`ALTER TABLE providers ADD COLUMN icon TEXT NOT NULL DEFAULT ''`,
		`ALTER TABLE shortcuts ADD COLUMN icon TEXT NOT NULL DEFAULT ''`,
	},
	{
		`ALTER TABLE providers ADD COLUMN edit_version BIGINT NOT NULL DEFAULT 1`,
		`ALTER TABLE shortcuts ADD COLUMN edit_version BIGINT NOT NULL DEFAULT 1`,
	},
	auth.TokenAccessMigration,
	auth.SessionMigration,
	auth.OIDCAdminMigration,
}

// Keep readers available for sessions and redirects even when all writers
// are waiting on locks or commits. Offline recovery only needs one pool.
type Database struct {
	Read, Write *sql.DB
}

func (db *Database) Close() error {
	if db.Read == db.Write {
		return db.Write.Close()
	}
	return errors.Join(db.Read.Close(), db.Write.Close())
}

func (db *Database) Stats() sql.DBStats {
	s := db.Read.Stats()
	if db.Read != db.Write {
		w := db.Write.Stats()
		s.MaxOpenConnections += w.MaxOpenConnections
		s.OpenConnections += w.OpenConnections
		s.InUse += w.InUse
		s.Idle += w.Idle
		s.WaitCount += w.WaitCount
		s.WaitDuration += w.WaitDuration
		s.MaxIdleClosed += w.MaxIdleClosed
		s.MaxIdleTimeClosed += w.MaxIdleTimeClosed
		s.MaxLifetimeClosed += w.MaxLifetimeClosed
	}
	return s
}

func (s Store) Engine() string {
	switch s.DB.Read.Driver().(type) {
	case *sqlite.Driver:
		return "SQLite"
	case *stdlib.Driver:
		return "PostgreSQL"
	default:
		return "unknown"
	}
}

func Open(ctx context.Context, dir, dsn string) (*Database, error) {
	return open(ctx, dir, dsn, false)
}

// OpenExisting avoids creating or migrating an installation during owner recovery.
func OpenExisting(ctx context.Context, dir, dsn string) (*Database, error) {
	return open(ctx, dir, dsn, true)
}

func open(ctx context.Context, dir, dsn string, existing bool) (*Database, error) {
	// PostgreSQL gets four connections for reads and four for writes, so lookups
	// stay fast while others write. With all eight shared, a 10,000-link test with
	// eight writers had a p95 lookup of 6 to 19 ms. With four reserved it was 1 to 2 ms.
	driver, reader, writers := "pgx", dsn, 4
	if dsn == "" {
		driver, writers = "sqlite", 1
		path, err := filepath.Abs(dir)
		if err != nil {
			return nil, err
		}
		if !existing {
			if err = os.MkdirAll(path, 0700); err != nil {
				return nil, err
			}
			// SQLite would create it readable by everyone. Its -wal and -shm files copy this mode.
			file, err := os.OpenFile(filepath.Join(path, "waystone.db"), os.O_RDWR|os.O_CREATE, 0600)
			if err != nil {
				return nil, err
			}
			file.Close()
		}
		dsn = sqliteURL(filepath.Join(path, "waystone.db")) + "?_busy_timeout=5000&_foreign_keys=1"
		if existing {
			dsn += "&mode=rw"
		} else {
			reader = dsn + "&mode=rw&_query_only=1"
			dsn += "&_journal_mode=WAL"
		}
		dsn += "&_txlock=immediate"
	} else if !strings.HasPrefix(dsn, "postgres://") && !strings.HasPrefix(dsn, "postgresql://") {
		return nil, errors.New("WAYSTONE_DATABASE_URL must be a PostgreSQL URL")
	}
	connect, cancel := context.WithTimeout(ctx, 15*time.Second)
	defer cancel()
	openPool := func(source string, limit int) (*sql.DB, error) {
		db, err := sql.Open(driver, source)
		if err != nil {
			return nil, errors.New("could not open database configuration")
		}
		db.SetMaxOpenConns(limit)
		db.SetMaxIdleConns(limit)
		if err := db.PingContext(connect); err != nil {
			db.Close()
			if driver == "pgx" {
				return nil, errors.New("cannot connect to PostgreSQL, check WAYSTONE_DATABASE_URL and server availability")
			}
			return nil, err
		}
		return db, nil
	}
	db, err := openPool(dsn, writers)
	if err != nil {
		return nil, err
	}
	pools := &Database{Read: db, Write: db}
	if existing {
		var version int
		if err = db.QueryRowContext(connect, "SELECT MAX(version) FROM schema_versions").Scan(&version); err != nil || version != len(migrations) {
			db.Close()
			return nil, errors.New("recovery requires an existing database matching this Waystone version")
		}
		return pools, nil
	}
	// Open both pools before a large index build can outlast the connection timeout.
	pools.Read, err = openPool(reader, 4)
	if err != nil {
		db.Close()
		return nil, err
	}
	if err = migrate(ctx, db); err != nil {
		pools.Close()
		return nil, fmt.Errorf("migrate database: %w", err)
	}
	return pools, nil
}

// sqliteURL turns an absolute path into a file URL, including on Windows.
func sqliteURL(path string) string {
	u := url.URL{Scheme: "file", Path: filepath.ToSlash(path)}
	if !strings.HasPrefix(u.Path, "/") {
		u.Path = "/" + u.Path
	}
	return u.String()
}

func migrate(ctx context.Context, db *sql.DB) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback()
	if _, err = tx.ExecContext(ctx, "CREATE TABLE IF NOT EXISTS schema_versions (version INTEGER PRIMARY KEY)"); err != nil {
		return err
	}
	var version int
	if err = tx.QueryRowContext(ctx, "SELECT COALESCE(MAX(version),0) FROM schema_versions").Scan(&version); err != nil {
		return err
	}
	if version > len(migrations) {
		return errors.New("database was created by a newer Waystone version")
	}
	for i := version; i < len(migrations); i++ {
		for _, stmt := range migrations[i] {
			if _, err = tx.ExecContext(ctx, stmt); err != nil {
				if stmt == auth.LocalUsernameIndex && uniqueViolation(err) {
					return errors.New("conflicting local usernames differ only by case. Rename one of each pair before upgrading")
				}
				return err
			}
		}
		if _, err = tx.ExecContext(ctx, "INSERT INTO schema_versions(version) VALUES($1)", i+1); err != nil {
			return err
		}
	}
	return tx.Commit()
}

func uniqueViolation(err error) bool {
	if pg, ok := errors.AsType[*pgconn.PgError](err); ok {
		return pg.Code == "23505"
	}
	sq, ok := errors.AsType[*sqlite.Error](err)
	return ok && sq.Code() == sqlite3.SQLITE_CONSTRAINT_UNIQUE
}

func providerKeyConflict(err error) bool {
	pg, ok := errors.AsType[*pgconn.PgError](err)
	return ok && pg.Code == "23503" && (pg.ConstraintName == "shortcuts_provider_fkey" || pg.ConstraintName == "keywords_provider_fkey")
}
