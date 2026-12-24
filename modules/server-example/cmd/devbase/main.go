package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/shl6688/devbase/modules/server-sdk/config"
	"github.com/shl6688/devbase/modules/server-sdk/ui"
	serverpkg "github.com/shl6688/devbase/modules/server/server"
)

const version = "0.1.0"

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, nil))

	configuration, err := config.FromEnv()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	if err := applyMigrations(ctx, configuration); err != nil {
		logger.Error("apply migrations", "error", err)
		os.Exit(1)
	}

	uiDir, uiFound, err := ui.Resolve(configuration.UIDir)
	if err != nil {
		logger.Error("resolve ui assets", "error", err)
		os.Exit(1)
	}
	if uiFound {
		logger.Info("ui assets resolved", "dir", uiDir)
	} else {
		logger.Warn("ui assets not found; serving API only",
			"hint", "build with pnpm -C ui/ui-example build or set UI_DIR")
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

	closeDemo, err := registerDemo(ctx, application, configuration, logger)
	if err != nil {
		logger.Error("register demo domains", "error", err)
		os.Exit(1)
	}

	// The probe face lives on its own port; its listener failures are logged and
	// never take the business face down.
	go serveHealth(ctx, configuration.HealthAddress(), logger)

	runErr := application.Run(ctx, configuration.Address())

	if err := closeDemo(); err != nil {
		logger.Warn("close demo database", "error", err)
	}

	if runErr != nil {
		logger.Error("run application", "error", runErr)
		os.Exit(1)
	}
}
