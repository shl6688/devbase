package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	"github.com/shl6688/devbase/modules/server-sdk/ui"
	serverpkg "github.com/shl6688/devbase/modules/server/server"
	ubamigrations "github.com/shl6688/devbase/solutions/uba/server/migrations"
)

const version = "0.1.0"

// ubaUILayouts lists dashboard build candidates: packaged next to the binary,
// then the checkout build. The devbase preview site is absent on purpose.
var ubaUILayouts = []string{
	filepath.Join("ui", "index.html"),
	filepath.Join("solutions", "uba", "web", "dist", "index.html"),
}

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	configuration, err := config.FromEnv()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	if configuration.ClickhouseDSN == "" {
		logger.Error("load configuration", "error", "CLICKHOUSE_DSN is required")
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := ubamigrations.Run(ctx, configuration.ClickhouseDSN); err != nil {
		logger.Error("apply migrations", "error", err)
		os.Exit(1)
	}

	uiDir, uiFound, err := ui.Resolve(configuration.UIDir, ubaUILayouts...)
	if err != nil {
		logger.Error("resolve ui assets", "error", err)
		os.Exit(1)
	}
	if uiFound {
		logger.Info("ui assets resolved", "dir", uiDir)
	} else {
		logger.Warn("ui assets not found; serving API only",
			"hint", "build with pnpm -C solutions/uba/web build or set UI_DIR")
	}

	application, err := serverpkg.New(serverpkg.Options{
		Name:        configuration.AppName,
		Version:     version,
		Environment: configuration.Environment,
		Logger:      logger,
		UIDir:       uiDir,
	})
	if err != nil {
		logger.Error("bootstrap application", "error", err)
		os.Exit(1)
	}

	runtime, err := registerAnalytics(ctx, application, configuration, logger)
	if err != nil {
		logger.Error("register analytics domain", "error", err)
		os.Exit(1)
	}
	defer func() { _ = runtime.Close() }()

	// The probe face lives on its own port; its listener failures are logged and
	// never take the business face down.
	go serveHealth(ctx, configuration.HealthAddress(), runtime.Ready, logger)

	if err := application.Run(ctx, configuration.Address()); err != nil {
		logger.Error("run application", "error", err)
		os.Exit(1)
	}
}
