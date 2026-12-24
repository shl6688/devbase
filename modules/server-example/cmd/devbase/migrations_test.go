package main

import (
	"context"
	"database/sql"
	"path/filepath"
	"strings"
	"testing"

	"github.com/shl6688/devbase/modules/server-sdk/config"

	// Registers the "sqlite" database/sql driver for the assertions below.
	_ "modernc.org/sqlite"
)

func TestApplyMigrationsSQLite(t *testing.T) {
	forms := []string{"path", "url"}

	for _, form := range forms {
		t.Run(form, func(t *testing.T) {
			file := filepath.Join(t.TempDir(), "wiring.db")
			dsn := file
			if form == "url" {
				dsn = "sqlite://" + filepath.ToSlash(file)
			}

			for i := 0; i < 2; i++ {
				if err := applyMigrations(context.Background(), config.Config{DatabaseDSN: dsn}); err != nil {
					t.Fatalf("applyMigrations() #%d error = %v", i+1, err)
				}
			}

			// The SQLite version table lives in the same file the DSN names, so
			// reopening the bare path proves the URL form addressed it.
			raw, err := sql.Open("sqlite", file)
			if err != nil {
				t.Fatalf("sql.Open() error = %v", err)
			}
			defer func() { _ = raw.Close() }()

			var version int64
			if err := raw.QueryRowContext(context.Background(), `SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
				t.Fatalf("query goose_db_version: %v", err)
			}
			if version != 2 {
				t.Fatalf("goose_db_version max = %d, want 2", version)
			}

			var tasks int
			if err := raw.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM tasks`).Scan(&tasks); err != nil {
				t.Fatalf("query tasks: %v", err)
			}
			if tasks != 0 {
				t.Fatalf("tasks count = %d, want 0", tasks)
			}
		})
	}
}

func TestApplyMigrationsRejectsUnsupportedScheme(t *testing.T) {
	err := applyMigrations(context.Background(), config.Config{DatabaseDSN: "postgres://devbase:secret@localhost/devbase"})
	if err == nil || !strings.Contains(err.Error(), "unsupported database scheme") {
		t.Fatalf("applyMigrations() error = %v, want unsupported scheme error", err)
	}
}
