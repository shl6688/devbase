package server

import (
	"bytes"
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
)

func newTestApp(t *testing.T) *App {
	t.Helper()

	app, err := New(Options{
		Name:    "devbase-test",
		Version: "0.0.0",
		Logger:  slog.New(slog.DiscardHandler),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	return app
}

func TestPanicRecovery(t *testing.T) {
	app := newTestApp(t)

	app.router.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/panic", nil))

	if recorder.Code != http.StatusInternalServerError {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusInternalServerError)
	}
}

func TestPanicIsLoggedWithRequestID(t *testing.T) {
	var logs bytes.Buffer

	app, err := New(Options{
		Name:    "devbase-test",
		Version: "0.0.0",
		Logger:  slog.New(slog.NewTextHandler(&logs, nil)),
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	app.router.Get("/panic", func(http.ResponseWriter, *http.Request) {
		panic("boom")
	})

	request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/panic", nil)
	request.Header.Set(requestIDHeader, "panic-request-id")
	app.Handler().ServeHTTP(httptest.NewRecorder(), request)

	for _, want := range []string{"http panic", "panic-request-id"} {
		if !strings.Contains(logs.String(), want) {
			t.Fatalf("panic log %q does not contain %q", logs.String(), want)
		}
	}
}

func TestMountAddsRoutesBehindMiddleware(t *testing.T) {
	app := newTestApp(t)

	app.Mount(func(router chi.Router) {
		router.Get("/mounted", func(response http.ResponseWriter, _ *http.Request) {
			response.WriteHeader(http.StatusNoContent)
		})
	})

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/mounted", nil))

	if recorder.Code != http.StatusNoContent {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNoContent)
	}
	if cacheControl := recorder.Header().Get("Cache-Control"); cacheControl != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cacheControl)
	}
	if id := recorder.Header().Get(requestIDHeader); id == "" {
		t.Fatal("X-Request-Id header is empty")
	}
}

func TestHealthIsNotOnBusinessFace(t *testing.T) {
	app := newTestApp(t)

	for _, path := range []string{"/healthz", "/readyz"} {
		recorder := httptest.NewRecorder()
		app.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, path, nil))

		if recorder.Code != http.StatusNotFound {
			t.Fatalf("%s status = %d, want %d", path, recorder.Code, http.StatusNotFound)
		}
	}
}

func TestUIServesUnmatchedPaths(t *testing.T) {
	root := t.TempDir()
	for name, content := range map[string]string{
		"index.html":                      "<html>app</html>",
		filepath.Join("assets", "app.js"): "console.log(1)",
	} {
		target := filepath.Join(root, name)
		if err := os.MkdirAll(filepath.Dir(target), 0o755); err != nil {
			t.Fatalf("MkdirAll() error = %v", err)
		}
		if err := os.WriteFile(target, []byte(content), 0o644); err != nil {
			t.Fatalf("WriteFile() error = %v", err)
		}
	}

	app, err := New(Options{
		Name:    "devbase-test",
		Version: "0.0.0",
		Logger:  slog.New(slog.DiscardHandler),
		UIDir:   root,
	})
	if err != nil {
		t.Fatalf("New() error = %v", err)
	}

	index := httptest.NewRecorder()
	app.Handler().ServeHTTP(index, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/auth/login", nil))
	if index.Code != http.StatusOK {
		t.Fatalf("client route status = %d, want 200", index.Code)
	}
	if body := index.Body.String(); body != "<html>app</html>" {
		t.Fatalf("client route body = %q, want the index page", body)
	}

	asset := httptest.NewRecorder()
	app.Handler().ServeHTTP(asset, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/assets/app.js", nil))
	if asset.Code != http.StatusOK {
		t.Fatalf("asset status = %d, want 200", asset.Code)
	}
	if cacheControl := asset.Header().Get("Cache-Control"); cacheControl != "public, max-age=31536000, immutable" {
		t.Fatalf("asset Cache-Control = %q, want immutable", cacheControl)
	}

	apiMiss := httptest.NewRecorder()
	app.Handler().ServeHTTP(apiMiss, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/missing", nil))
	if apiMiss.Code != http.StatusNotFound {
		t.Fatalf("api typo status = %d, want 404", apiMiss.Code)
	}
	if body := apiMiss.Body.String(); strings.Contains(body, "<html>") {
		t.Fatalf("api typo body = %q, want a plain 404 rather than the index page", body)
	}
}

func TestMiddlewareAppliesToUnmatchedRoutes(t *testing.T) {
	app := newTestApp(t)

	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/missing", nil))

	if recorder.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusNotFound)
	}
	if id := recorder.Header().Get(requestIDHeader); id == "" {
		t.Fatal("X-Request-Id header is empty")
	}
	if cacheControl := recorder.Header().Get("Cache-Control"); cacheControl != "no-store" {
		t.Fatalf("Cache-Control = %q, want no-store", cacheControl)
	}
}

func TestRequestIDHandling(t *testing.T) {
	app := newTestApp(t)

	t.Run("valid inbound id is echoed", func(t *testing.T) {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/missing", nil)
		request.Header.Set(requestIDHeader, "abc-123_ok")

		recorder := httptest.NewRecorder()
		app.Handler().ServeHTTP(recorder, request)

		if got := recorder.Header().Get(requestIDHeader); got != "abc-123_ok" {
			t.Fatalf("X-Request-Id = %q, want the inbound id", got)
		}
	})

	t.Run("invalid inbound id is replaced", func(t *testing.T) {
		const invalid = "not a valid id"
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/missing", nil)
		request.Header.Set(requestIDHeader, invalid)

		recorder := httptest.NewRecorder()
		app.Handler().ServeHTTP(recorder, request)

		if got := recorder.Header().Get(requestIDHeader); got == invalid || got == "" {
			t.Fatalf("X-Request-Id = %q, want a generated id", got)
		}
	})
}

func TestRequestSizeLimit(t *testing.T) {
	app := newTestApp(t)

	app.router.Post("/echo", func(response http.ResponseWriter, request *http.Request) {
		if _, err := io.ReadAll(request.Body); err != nil {
			http.Error(response, err.Error(), http.StatusRequestEntityTooLarge)
			return
		}
		response.WriteHeader(http.StatusNoContent)
	})

	oversized := bytes.NewReader(make([]byte, maxRequestBytes+1))
	recorder := httptest.NewRecorder()
	app.Handler().ServeHTTP(recorder, httptest.NewRequestWithContext(t.Context(), http.MethodPost, "/echo", oversized))

	if recorder.Code != http.StatusRequestEntityTooLarge {
		t.Fatalf("oversized body status = %d, want %d", recorder.Code, http.StatusRequestEntityTooLarge)
	}
}

func TestRunStopsOnContextCancel(t *testing.T) {
	app := newTestApp(t)

	ctx, cancel := context.WithCancel(context.Background())
	errCh := make(chan error, 1)

	go func() {
		errCh <- app.Run(ctx, "127.0.0.1:0")
	}()

	cancel()

	select {
	case err := <-errCh:
		if err != nil {
			t.Fatalf("Run() error = %v", err)
		}
	case <-time.After(5 * time.Second):
		t.Fatal("Run() did not stop after context cancellation")
	}
}
