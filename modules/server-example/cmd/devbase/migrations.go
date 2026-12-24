package main

import (
	"context"
	"embed"
	"fmt"
	"io/fs"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	"github.com/shl6688/devbase/modules/server-sdk/migrations"
	clickhousemigrations "github.com/shl6688/devbase/modules/server-sdk/migrations/clickhouse"
	mysqlmigrations "github.com/shl6688/devbase/modules/server-sdk/migrations/mysql"
	sqlitemigrations "github.com/shl6688/devbase/modules/server-sdk/migrations/sqlite"
)

//go:embed migrations/mysql/*.sql
var mysqlMigrationFiles embed.FS

//go:embed migrations/sqlite/*.sql
var sqliteMigrationFiles embed.FS

//go:embed migrations/clickhouse/*.sql
var clickhouseMigrationFiles embed.FS

const migrationLock = "devbase_migrations"

// applyMigrations runs the embedded schema migrations before the HTTP listener
// starts. DATABASE_DSN selects MySQL or SQLite (see migrations.Resolve); a
// dialect is skipped when its DSN is not configured.
//
// This file, the migrations/ directory and the call in main.go are the only
// migration wiring in the executable. A service without a database can delete
// them, the server-sdk/migrations packages and the goose/driver requirements
// from go.mod, then run go mod tidy.
func applyMigrations(ctx context.Context, configuration config.Config) error {
	if configuration.DatabaseDSN != "" {
		kind, dsn, err := migrations.Resolve(configuration.DatabaseDSN)
		if err != nil {
			return fmt.Errorf("resolve database dsn: %w", err)
		}

		switch kind {
		case migrations.SQLite:
			root, err := fs.Sub(sqliteMigrationFiles, "migrations/sqlite")
			if err != nil {
				return fmt.Errorf("resolve sqlite migrations: %w", err)
			}
			if err := sqlitemigrations.Run(ctx, dsn, root); err != nil {
				return fmt.Errorf("migrate sqlite: %w", err)
			}
		case migrations.MySQL:
			root, err := fs.Sub(mysqlMigrationFiles, "migrations/mysql")
			if err != nil {
				return fmt.Errorf("resolve mysql migrations: %w", err)
			}
			if err := mysqlmigrations.Run(ctx, dsn, migrationLock, root); err != nil {
				return fmt.Errorf("migrate mysql: %w", err)
			}
		default:
			return fmt.Errorf("unsupported database dialect %q", kind)
		}
	}

	if configuration.ClickhouseDSN != "" {
		root, err := fs.Sub(clickhouseMigrationFiles, "migrations/clickhouse")
		if err != nil {
			return fmt.Errorf("resolve clickhouse migrations: %w", err)
		}
		if err := clickhousemigrations.Run(ctx, configuration.ClickhouseDSN, root); err != nil {
			return fmt.Errorf("migrate clickhouse: %w", err)
		}
	}

	return nil
}
