package main

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"time"
)

// serveHealth runs the dedicated health probe face until ctx is cancelled.
// It is a plain net/http listener, independent from the chi business face: no
// middleware, no access log and no authentication, so kubelet probes keep
// working when business routes or middleware change.
//
// A listen failure is only logged, never fatal: the main face keeps serving and
// the probe result is what decides whether the pod restarts.
func serveHealth(ctx context.Context, address string, logger *slog.Logger) {
	probe := &http.Server{
		Addr:              address,
		Handler:           healthHandler(),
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

// healthHandler serves the probe routes: liveness answers ok, readiness
// answers ready. Both are plain text; nothing from the business router is reused.
func healthHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /healthz", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("ok"))
	})
	mux.HandleFunc("GET /readyz", func(response http.ResponseWriter, _ *http.Request) {
		_, _ = response.Write([]byte("ready"))
	})

	return mux
}
