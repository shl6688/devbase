// Package clickhouse applies ClickHouse schema migrations through goose:
// forward-only SQL files in goose naming (NNNNN_description.sql).
//
// The DSN should not name a database that the first migrations is expected to
// create; goose's version table lives in the connection's default database.
package clickhouse

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"

	// Registers the "clickhouse" database/sql driver.
	_ "github.com/ClickHouse/clickhouse-go/v2"
	"github.com/pressly/goose/v3"
)

// Run applies all pending migrations from fsys to the ClickHouse server given
// by dsn. No advisory dblock is used: the idempotent DDL is safe under
// concurrent replicas, and an interrupted migrations is retried on the next
// startup because its version was not recorded.
func Run(ctx context.Context, dsn string, fsys fs.FS) error {
	if dsn == "" {
		return fmt.Errorf("clickhouse dsn is empty")
	}

	db, err := sql.Open("clickhouse", dsn)
	if err != nil {
		return fmt.Errorf("open clickhouse: %w", err)
	}
	defer func() { _ = db.Close() }()

	provider, err := goose.NewProvider(goose.DialectClickHouse, db, fsys)
	if err != nil {
		return fmt.Errorf("create migrations provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply clickhouse migrations: %w", err)
	}
	return nil
}
