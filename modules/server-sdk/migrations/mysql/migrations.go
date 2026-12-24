// Package mysql applies MySQL schema migrations through goose: forward-only
// SQL files in goose naming (NNNNN_description.sql). Applied versions are
// recorded in the goose_db_version table managed by goose.
package mysql

import (
	"context"
	"database/sql"
	"fmt"
	"io/fs"
	"time"

	mysqldriver "github.com/go-sql-driver/mysql"
	"github.com/pressly/goose/v3"
)

// Run applies all pending migrations from fsys to the MySQL database given by
// dsn. A MySQL advisory named dblock serializes concurrent instances; lockName
// must be unique per service.
func Run(ctx context.Context, dsn string, lockName string, fsys fs.FS) error {
	if dsn == "" {
		return fmt.Errorf("mysql dsn is empty")
	}
	if lockName == "" {
		return fmt.Errorf("mysql migrations dblock name is empty")
	}

	cfg, err := mysqldriver.ParseDSN(dsn)
	if err != nil {
		return fmt.Errorf("parse mysql dsn: %w", err)
	}

	db, err := sql.Open("mysql", cfg.FormatDSN())
	if err != nil {
		return fmt.Errorf("open mysql: %w", err)
	}
	defer func() { _ = db.Close() }()

	conn, err := db.Conn(ctx)
	if err != nil {
		return fmt.Errorf("acquire mysql connection: %w", err)
	}
	defer func() { _ = conn.Close() }()

	// Hold the advisory dblock on a dedicated connection. Comparing GET_LOCK
	// results is required because a timeout returns 0 instead of an error.
	var locked sql.NullInt64
	if err := conn.QueryRowContext(ctx, `SELECT GET_LOCK(?, 300)`, lockName).Scan(&locked); err != nil {
		return fmt.Errorf("acquire migrations dblock %q: %w", lockName, err)
	}
	if !locked.Valid || locked.Int64 != 1 {
		return fmt.Errorf("acquire migrations dblock %q: timed out", lockName)
	}
	defer func() {
		releaseContext, cancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer cancel()
		var released sql.NullInt64
		_ = conn.QueryRowContext(releaseContext, `SELECT RELEASE_LOCK(?)`, lockName).Scan(&released)
	}()

	provider, err := goose.NewProvider(goose.DialectMySQL, db, fsys)
	if err != nil {
		return fmt.Errorf("create migrations provider: %w", err)
	}
	if _, err := provider.Up(ctx); err != nil {
		return fmt.Errorf("apply migrations: %w", err)
	}
	return nil
}
