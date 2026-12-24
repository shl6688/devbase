package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"strings"

	_ "github.com/go-sql-driver/mysql"
	_ "modernc.org/sqlite"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	"github.com/shl6688/devbase/modules/server-sdk/migrations"
	taskdao "github.com/shl6688/devbase/modules/server/dao"
	serverpkg "github.com/shl6688/devbase/modules/server/server"
	serverrest "github.com/shl6688/devbase/modules/server/server/rest"
	taskservice "github.com/shl6688/devbase/modules/server/service"
)

// registerDemo wires the task demo when DATABASE_DSN is configured. The task
// routes are public; without a DSN the demo stays disabled so a service without
// a database still boots. The table is created by applyMigrations.
func registerDemo(
	ctx context.Context,
	application *serverpkg.App,
	configuration config.Config,
	logger *slog.Logger,
) (func() error, error) {
	if configuration.DatabaseDSN == "" {
		logger.Warn("demo domain disabled; set DATABASE_DSN to serve /api/tasks")
		return func() error { return nil }, nil
	}

	kind, dsn, err := migrations.Resolve(configuration.DatabaseDSN)
	if err != nil {
		return nil, fmt.Errorf("resolve demo database dsn: %w", err)
	}

	var driver string
	switch kind {
	case migrations.SQLite:
		driver = "sqlite"
	case migrations.MySQL:
		driver = "mysql"
	default:
		return nil, fmt.Errorf("unsupported demo database dialect %q", kind)
	}

	// The migration runner opens its own connection. A plain :memory: database
	// does not share its schema with the connection opened below, so the demo
	// would answer every request with "no such table"; skip it instead.
	if kind == migrations.SQLite && strings.Contains(dsn, ":memory:") && !strings.Contains(dsn, "cache=shared") {
		logger.Warn("demo domains disabled; :memory: DSNs do not share the migrated schema, use a file-backed DATABASE_DSN")
		return func() error { return nil }, nil
	}

	db, err := sql.Open(driver, dsn)
	if err != nil {
		return nil, fmt.Errorf("open demo database: %w", err)
	}

	if kind == migrations.SQLite {
		// SQLite allows one writer at a time; serializing access keeps the demo
		// free of SQLITE_BUSY handling.
		db.SetMaxOpenConns(1)
		db.SetMaxIdleConns(1)
	}

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping demo database: %w", err)
	}

	taskDAO := taskdao.NewTaskDAO(db)
	taskHandler := serverrest.NewTaskHandler(taskservice.NewTaskService(taskDAO), taskDAO, logger)

	application.Mount(taskHandler.RegisterRoutes)

	logger.Info("demo domain enabled", "tasks", "/api/tasks", "dialect", kind)

	return db.Close, nil
}
