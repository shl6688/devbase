// Package migrations applies the embedded ClickHouse schema for the UBA demo.
// Both cmd/uba and cmd/seed call it before using the table.
package migrations

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	clickhousemigrations "github.com/shl6688/devbase/modules/server-sdk/migrations/clickhouse"
)

//go:embed clickhouse/*.sql
var files embed.FS

// Run applies every pending migration to the ClickHouse server given by dsn.
// The DSN does not name a database: the demo tables are created as uba.*.
func Run(ctx context.Context, dsn string) error {
	if dsn == "" {
		return fmt.Errorf("uba: clickhouse dsn is empty")
	}

	root, err := fs.Sub(files, "clickhouse")
	if err != nil {
		return fmt.Errorf("uba: resolve migrations: %w", err)
	}

	if err := clickhousemigrations.Run(ctx, dsn, root); err != nil {
		return fmt.Errorf("uba: migrate clickhouse: %w", err)
	}

	return nil
}
