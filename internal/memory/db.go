// Package memory persists everything CubeTrail remembers in a local SQLite database.
package memory

import (
	"context"
	"database/sql"
	"embed"
	"errors"
	"fmt"
	"io/fs"
	"net/url"

	_ "modernc.org/sqlite" // Registers the pure Go "sqlite" driver.
)

//go:embed migrations/*.sql
var embeddedMigrations embed.FS

// Store is the only access point to the database. It is safe for concurrent use.
type Store struct {
	db *sql.DB
}

// Open opens the database file, creating and migrating it when needed.
func Open(ctx context.Context, path string) (*Store, error) {
	migrations, err := fs.Sub(embeddedMigrations, "migrations")
	if err != nil {
		return nil, err
	}
	db, err := openDatabase(ctx, path, migrations)
	if err != nil {
		return nil, err
	}
	return &Store{db: db}, nil
}

// Close waits for running queries and closes the database.
func (s *Store) Close() error { return s.db.Close() }

func openDatabase(ctx context.Context, path string, migrations fs.FS) (*sql.DB, error) {
	db, err := sql.Open("sqlite", dataSourceName(path))
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	if err := migrate(ctx, db, migrations); err != nil {
		return nil, errors.Join(err, db.Close())
	}
	return db, nil
}

// dataSourceName sets the pragmas in the URL so that every pooled connection gets them.
func dataSourceName(path string) string {
	options := url.Values{
		"_pragma": {"busy_timeout(10000)", "journal_mode(WAL)", "foreign_keys(ON)", "synchronous(NORMAL)"},
		// Taking the write lock upfront makes busy_timeout work: a transaction that
		// starts reading and later writes would fail at once with SQLITE_BUSY.
		"_txlock": {"immediate"},
	}
	return (&url.URL{Scheme: "file", OmitHost: true, Path: path, RawQuery: options.Encode()}).String()
}

// inTransaction commits when work succeeds and rolls back otherwise.
func (s *Store) inTransaction(ctx context.Context, work func(*sql.Tx) error) error {
	return inTransaction(ctx, s.db, work)
}

func inTransaction(ctx context.Context, db *sql.DB, work func(*sql.Tx) error) error {
	tx, err := db.BeginTx(ctx, nil)
	if err != nil {
		return fmt.Errorf("start transaction: %w", err)
	}
	defer tx.Rollback() // No effect after a successful commit.
	if err := work(tx); err != nil {
		return err
	}
	if err := tx.Commit(); err != nil {
		return fmt.Errorf("commit transaction: %w", err)
	}
	return nil
}
