package main

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"

	// Registers the "clickhouse" database/sql driver.
	_ "github.com/ClickHouse/clickhouse-go/v2"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	serverpkg "github.com/shl6688/devbase/modules/server/server"
	eventsdao "github.com/shl6688/devbase/solutions/uba/server/dao"
	serverrest "github.com/shl6688/devbase/solutions/uba/server/server/rest"
	analyticsservice "github.com/shl6688/devbase/solutions/uba/server/service"
)

// analyticsRuntime owns the ClickHouse pool for the process.
type analyticsRuntime struct {
	db *sql.DB
}

// Ready reports whether ClickHouse still answers; it backs /readyz.
func (r *analyticsRuntime) Ready(ctx context.Context) error {
	return r.db.PingContext(ctx)
}

// Close releases the pool.
func (r *analyticsRuntime) Close() error {
	return r.db.Close()
}

// registerAnalytics wires ClickHouse → dao → service → handler and mounts the
// /api/uba/v1/* routes on the host application.
func registerAnalytics(
	ctx context.Context,
	application *serverpkg.App,
	configuration config.Config,
	logger *slog.Logger,
) (*analyticsRuntime, error) {
	if configuration.ClickhouseDSN == "" {
		return nil, fmt.Errorf("CLICKHOUSE_DSN is required")
	}

	db, err := sql.Open("clickhouse", configuration.ClickhouseDSN)
	if err != nil {
		return nil, fmt.Errorf("open clickhouse: %w", err)
	}

	// A dashboard issues a handful of concurrent queries per page; a small pool
	// keeps them from queueing on one connection.
	db.SetMaxOpenConns(8)
	db.SetMaxIdleConns(4)

	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, fmt.Errorf("ping clickhouse: %w", err)
	}

	service := analyticsservice.NewAnalyticsService(eventsdao.NewEventsDAO(db))
	handler := serverrest.NewAnalyticsHandler(service, logger)
	application.Mount(handler.RegisterRoutes)

	logger.Info("uba domain enabled", "table", "uba.events")

	return &analyticsRuntime{db: db}, nil
}
