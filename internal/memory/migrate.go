package memory

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"slices"
)

// migrate applies the pending files in name order. The position of a file is its
// version, kept in PRAGMA user_version, so released files must never change or move.
func migrate(ctx context.Context, db *sql.DB, migrations fs.FS) error {
	files, err := fs.Glob(migrations, "*.sql")
	if err != nil {
		return err
	}
	slices.Sort(files)

	var current int
	if err := db.QueryRowContext(ctx, "PRAGMA user_version").Scan(&current); err != nil {
		return fmt.Errorf("read database version: %w", err)
	}
	if current > len(files) {
		return fmt.Errorf("the database is from a newer version of CubeTrail (%d, this one knows up to %d)", current, len(files))
	}

	for index := current; index < len(files); index++ {
		script, err := fs.ReadFile(migrations, files[index])
		if err != nil {
			return err
		}
		err = inTransaction(ctx, db, func(tx *sql.Tx) error {
			if _, err := tx.ExecContext(ctx, string(script)); err != nil {
				return err
			}
			_, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", index+1))
			return err
		})
		if err != nil {
			return fmt.Errorf("apply migration %s: %w", files[index], err)
		}
	}
	return nil
}
