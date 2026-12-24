// Package sqlite applies SQLite schema migrations through goose: forward-only
// SQL files in goose naming (NNNNN_description.sql).
//
// SQLite serializes writers on the database file, so no advisory lock is used.
// The driver is pure Go, which keeps the module buildable without CGO.
package sqlite

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	"github.com/pressly/goose/v3"

	// Registers the "sqlite" database/sql driver.
	_ "modernc.org/sqlite"
)

// Run applies all pending migrations from fsys to the SQLite database given by
// dsn. dsn is a plain file name or a file: URI, optionally followed by
// modernc.org/sqlite parameters such as _pragma.
func Run(ctx context.Context, dsn string, fsys fs.FS) error {
	if dsn == "" {
		return fmt.Errorf("sqlite dsn is empty")
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return fmt.Errorf("open sqlite: %w", err)
	}
	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectSQLite3, db, fsys)
	if err != nil {
		return fmt.Errorf("create migration provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply sqlite migrations: %w", err)
	}
	return nil
}
