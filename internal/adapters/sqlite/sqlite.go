// Package sqlite implements the application's persistence ports on SQLite.
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"

	"github.com/pressly/goose/v3"
	_ "modernc.org/sqlite" // registers the "sqlite" database/sql driver

	"github.com/jmmorell/mealmanager/internal/adapters/sqlite/sqlcgen"
	"github.com/jmmorell/mealmanager/internal/app"
)

//go:embed migrations/*.sql
var migrations embed.FS

// pragmas apply to every pooled connection, which is why they live in the DSN.
const pragmas = "_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)&_pragma=journal_mode(WAL)"

// DB is an open database with all migrations applied.
type DB struct {
	sql      *sql.DB
	queries  *sqlcgen.Queries
	migrator *goose.Provider
}

// Open opens the database at path, creating it if needed, and migrates it.
// Several processes can open the same database at once: they migrate in turn.
func Open(ctx context.Context, path string) (*DB, error) {
	unlock, err := lockMigrations(ctx, path)
	if err != nil {
		return nil, err
	}
	db, err := openLocked(ctx, path)
	if err := errors.Join(err, unlock()); err != nil {
		if db != nil {
			err = errors.Join(err, db.Close())
		}
		return nil, err
	}
	return db, nil
}

// openLocked opens and migrates the database while holding the migration lock,
// which also covers the switch of a new database to WAL.
func openLocked(ctx context.Context, path string) (*DB, error) {
	conn, err := sql.Open("sqlite", dsn(path, pragmas))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}

	db, err := migrate(ctx, conn)
	if err != nil {
		return nil, errors.Join(err, conn.Close())
	}
	return db, nil
}

// dsn names the database at path for the driver, with the given parameters.
func dsn(path, parameters string) string {
	return "file:" + (&url.URL{Path: path}).EscapedPath() + "?" + parameters
}

func migrate(ctx context.Context, conn *sql.DB) (*DB, error) {
	files, err := fs.Sub(migrations, "migrations")
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	migrator, err := goose.NewProvider(goose.DialectSQLite3, conn, files)
	if err != nil {
		return nil, fmt.Errorf("load migrations: %w", err)
	}
	if _, err := migrator.Up(ctx); err != nil {
		return nil, fmt.Errorf("apply migrations: %w", err)
	}
	return &DB{sql: conn, queries: sqlcgen.New(conn), migrator: migrator}, nil
}

// Ping checks that the database answers queries.
func (db *DB) Ping(ctx context.Context) error {
	if _, err := db.queries.Ping(ctx); err != nil {
		return fmt.Errorf("ping database: %w", err)
	}
	return nil
}

// SchemaVersion returns the version of the last applied migration.
func (db *DB) SchemaVersion(ctx context.Context) (int64, error) {
	version, err := db.migrator.GetDBVersion(ctx)
	if err != nil {
		return 0, fmt.Errorf("read schema version: %w", err)
	}
	return version, nil
}

// Close closes the database.
func (db *DB) Close() error {
	return db.sql.Close()
}

// found returns app.ErrNotFound if a statement that targets one row by id
// affected none.
func found(rows int64) error {
	if rows == 0 {
		return app.ErrNotFound
	}
	return nil
}
