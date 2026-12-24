package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"io/fs"
	"path/filepath"
	"strings"
	"testing"

	// Registers the "sqlite" database/sql driver for the assertions below.
	_ "modernc.org/sqlite"
)

//go:embed testdata/*.sql
var testFiles embed.FS

func testFS(t *testing.T) fs.FS {
	t.Helper()
	sub, err := fs.Sub(testFiles, "testdata")
	if err != nil {
		t.Fatalf("fs.Sub() error = %v", err)
	}
	return sub
}

func TestRunFreshAndIdempotent(t *testing.T) {
	dsn := filepath.Join(t.TempDir(), "migrate_test.db")

	for i := 0; i < 2; i++ {
		if err := Run(context.Background(), dsn, testFS(t)); err != nil {
			t.Fatalf("Run() #%d error = %v", i+1, err)
		}
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	var itemsTable int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM sqlite_master WHERE type = 'table' AND name = 'mig_test_items'`).Scan(&itemsTable); err != nil {
		t.Fatalf("query sqlite_master: %v", err)
	}
	if itemsTable != 1 {
		t.Fatalf("mig_test_items table count = %d, want 1", itemsTable)
	}

	var seedRows int
	if err := db.QueryRowContext(context.Background(), `SELECT COUNT(*) FROM mig_test_items WHERE tag = 'seed'`).Scan(&seedRows); err != nil {
		t.Fatalf("query seed rows: %v", err)
	}
	if seedRows != 1 {
		t.Fatalf("seed rows = %d, want 1", seedRows)
	}

	var version int64
	if err := db.QueryRowContext(context.Background(), `SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("query goose_db_version: %v", err)
	}
	if version != 2 {
		t.Fatalf("goose_db_version max = %d, want 2", version)
	}
}

func TestRunRejectsEmptyDSN(t *testing.T) {
	err := Run(context.Background(), "", nil)
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("Run() error = %v, want empty dsn error", err)
	}
}

func TestRunFileURI(t *testing.T) {
	dsn := "file:" + filepath.ToSlash(filepath.Join(t.TempDir(), "uri_test.db"))

	if err := Run(context.Background(), dsn, testFS(t)); err != nil {
		t.Fatalf("Run() error = %v", err)
	}

	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	var version int64
	if err := db.QueryRowContext(context.Background(), `SELECT MAX(version_id) FROM goose_db_version`).Scan(&version); err != nil {
		t.Fatalf("query goose_db_version: %v", err)
	}
	if version != 2 {
		t.Fatalf("goose_db_version max = %d, want 2", version)
	}
}
