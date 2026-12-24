package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// serveHealth runs the dedicated health probe face until ctx is cancelled. It
// is a plain net/http listener, independent from the chi business face: no
// middleware, no access log and no authentication.
//
// Readiness calls ready, which pings ClickHouse; liveness stays process-local.
// A listen failure is only logged, never fatal.
func serveHealth(ctx context.Context, address string, ready func(context.Context) error, logger *slog.Logger) {
	probe := &http.Server{
		Addr:              address,
		Handler:           healthHandler(ready),
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       5 * time.Second,
		WriteTimeout:      5 * time.Second,
		IdleTimeout:       30 * time.Second,
		MaxHeaderBytes:    16 << 10,
		ErrorLog:          slog.NewLogLogger(logger.Handler(), slog.LevelError),
	}

	errCh := make(chan error, 1)

	go func() {
		logger.Info("health probe listening", "address", address)
		errCh <- probe.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := probe.Shutdown(shutdownCtx); err != nil {
			logger.Error("health probe shutdown failed", "error", err)
			return
		}

		logger.Info("health probe stopped")
	case err := <-errCh:
		if err != nil && !errors.Is(err, http.ErrServerClosed) {
			logger.Error("health probe failed", "address", address, "error", err)
		}
	}
}

// healthHandler serves the probe routes. Readiness reflects the ClickHouse
// connection; liveness only proves the process is up.
func healthHandler(ready func(context.Context) error) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(response http.ResponseWriter, request *http.Request) {
		ctx, cancel := context.WithTimeout(request.Context(), 2*time.Second)
		defer cancel()

		if err := ready(ctx); err != nil {
			response.WriteHeader(http.StatusServiceUnavailable)
			_, _ = response.Write([]byte("unavailable"))
			return
		}

		_, _ = response.Write([]byte("ready"))
	})

	return mux
}
