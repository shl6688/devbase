package main

import (
	"context"
	"log/slog"
	"net"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"
)

func testLogger() *slog.Logger {
	return slog.New(slog.DiscardHandler)
}

func TestHealthHandler(t *testing.T) {
	probe := healthHandler()

	tests := []struct {
		path string
		body string
	}{
		{path: "/healthz", body: "ok"},
		{path: "/readyz", body: "ready"},
	}

	for _, test := range tests {
		t.Run(test.path, func(t *testing.T) {
			recorder := httptest.NewRecorder()
			probe.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, test.path, nil))

			if recorder.Code != http.StatusOK {
				t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
			}

			if got := recorder.Body.String(); got != test.body {
				t.Fatalf("body = %q, want %q", got, test.body)
			}
		})
	}
}

func TestHealthHandlerRejectsNonGet(t *testing.T) {
	probe := healthHandler()
	recorder := httptest.NewRecorder()

	probe.ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/healthz", nil))

	if recorder.Code != http.StatusMethodNotAllowed {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusMethodNotAllowed)
	}
}

func TestServeHealthStopsOnContextCancel(t *testing.T) {
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})

	go func() {
		serveHealth(ctx, "127.0.0.1:0", testLogger())
		close(done)
	}()

	cancel()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveHealth() did not stop after context cancellation")
	}
}

func TestServeHealthListenFailureIsNotFatal(t *testing.T) {
	var listenConfig net.ListenConfig
	occupied, err := listenConfig.Listen(context.Background(), "tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatalf("occupy probe port: %v", err)
	}
	defer func() { _ = occupied.Close() }()

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	done := make(chan struct{})
	go func() {
		serveHealth(ctx, occupied.Addr().String(), testLogger())
		close(done)
	}()

	select {
	case <-done:
	case <-time.After(5 * time.Second):
		t.Fatal("serveHealth() did not return when the probe address is in use")
	}
}
