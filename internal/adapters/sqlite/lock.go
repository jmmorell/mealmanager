package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
)

// lockSuffix is added to the path of a database to name its migration lock.
const lockSuffix = ".migration-lock"

// lockPragmas make a process wait for the others that are migrating.
const lockPragmas = "_pragma=busy_timeout(30000)&_txlock=exclusive"

// lockMigrations waits until no other process is migrating the database at
// path, and returns a function that lets the next one in.
//
// goose has no lock for SQLite, and a transaction on the database itself can't
// be one, because goose opens its own. The lock is therefore an exclusive
// transaction on an empty database next to it, which the operating system
// releases if the process dies. The file stays: deleting it would let a
// process lock the old file while another locks a new one.
func lockMigrations(ctx context.Context, path string) (func() error, error) {
	conn, err := sql.Open("sqlite", dsn(path+lockSuffix, lockPragmas))
	if err != nil {
		return nil, fmt.Errorf("lock migrations: %w", err)
	}
	tx, err := conn.BeginTx(ctx, nil)
	if err != nil {
		return nil, errors.Join(fmt.Errorf("lock migrations: %w", err), conn.Close())
	}
	return func() error {
		if err := errors.Join(tx.Rollback(), conn.Close()); err != nil {
			return fmt.Errorf("unlock migrations: %w", err)
		}
		return nil
	}, nil
}
