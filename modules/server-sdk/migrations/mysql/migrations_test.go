package mysql

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"strings"
	"testing"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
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

func openTestDB(t *testing.T) (*sql.DB, string) {
	t.Helper()
	dsn := os.Getenv("MIGRATION_TEST_DSN")
	if dsn == "" {
		t.Skip("MIGRATION_TEST_DSN is not configured")
	}
	admin, err := sql.Open("mysql", dsn)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	t.Cleanup(func() { _ = admin.Close() })
	if err := admin.PingContext(context.Background()); err != nil {
		t.Fatalf("admin ping: %v", err)
	}
	return admin, dsn
}

func scratchDB(t *testing.T, admin *sql.DB, dsn string) string {
	t.Helper()
	name := fmt.Sprintf("migration_test_%d", time.Now().UnixNano()%1e9)
	if _, err := admin.ExecContext(context.Background(), "CREATE DATABASE "+name); err != nil {
		t.Fatalf("CREATE DATABASE: %v", err)
	}
	t.Cleanup(func() { _, _ = admin.ExecContext(context.Background(), "DROP DATABASE IF EXISTS "+name) })
	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		t.Fatalf("ParseDSN() error = %v", err)
	}
	cfg.DBName = name
	return cfg.FormatDSN()
}

func TestRunFreshAndIdempotent(t *testing.T) {
	admin, dsn := openTestDB(t)
	scratch := scratchDB(t, admin, dsn)

	for i := 0; i < 2; i++ {
		if err := Run(context.Background(), scratch, "devbase_migration_test", testFS(t)); err != nil {
			t.Fatalf("Run() #%d error = %v", i+1, err)
		}
	}

	db, err := sql.Open("mysql", scratch)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer func() { _ = db.Close() }()

	var itemsTable bool
	if err := db.QueryRowContext(context.Background(), `SELECT EXISTS(SELECT 1 FROM information_schema.tables
		WHERE table_schema = DATABASE() AND table_name = 'mig_test_items')`).Scan(&itemsTable); err != nil {
		t.Fatalf("query items table: %v", err)
	}
	if !itemsTable {
		t.Fatal("mig_test_items table was not created")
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
	err := Run(context.Background(), "", "devbase_migration_test", testFS(t))
	if err == nil || !strings.Contains(err.Error(), "empty") {
		t.Fatalf("Run() error = %v, want empty dsn error", err)
	}
}
