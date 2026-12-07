package main

import (
	"context"
	"log/slog"
	"os"
	"os/signal"
	"syscall"

	"github.com/shl6688/devbase/modules/kernel/config"
	"github.com/shl6688/devbase/modules/kernel/plugin"
	server "github.com/shl6688/devbase/modules/server"
	"github.com/shl6688/devbase/modules/server/internal/plugins"
	"github.com/shl6688/devbase/modules/server/internal/web"
)

const version = "0.1.0"

func main() {
	logger := slog.New(slog.NewTextHandler(os.Stdout, &slog.HandlerOptions{
		Level: slog.LevelInfo,
	}))

	configuration, err := config.FromEnv()
	if err != nil {
		logger.Error("load configuration", "error", err)
		os.Exit(1)
	}

	registry := plugin.NewRegistry()
	plugins.Register(registry)

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	application, err := server.New(ctx, server.Options{
		Name:       configuration.AppName,
		Version:    version,
		Registry:   registry,
		Logger:     logger,
		Config:     configuration.AsMap(),
		CORSOrigin: configuration.CORSOrigin,

		Concurrency: configuration.APIConcurrency,
		Timeout:     configuration.APITimeout,
		BodyLimit:   configuration.APIBodyLimit,
		RateLimit:   configuration.APIRateLimit,
	})
	if err != nil {
		logger.Error("bootstrap application", "error", err)
		os.Exit(1)
	}

	if err := application.RunWith(ctx, configuration.Address(), web.Wrap(application.Handler(), web.Options{
		AppName:     configuration.AppName,
		AppVersion:  version,
		Environment: configuration.Environment,
	})); err != nil {
		logger.Error("run application", "error", err)
		os.Exit(1)
	}
}
