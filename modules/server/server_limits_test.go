package server_test

import (
	"context"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/shl6688/devbase/modules/kernel/plugin"
	server "github.com/shl6688/devbase/modules/server"
)

type routePlugin struct {
	name     string
	register func(chi.Router)
}

func (p routePlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{Name: p.name, DisplayName: p.name, Version: "0.0.1"}
}

func (p routePlugin) Register(_ context.Context, runtime *plugin.Runtime) error {
	p.register(runtime.Router)
	return nil
}

func testApp(t *testing.T, routes func(chi.Router), options server.Options) *httptest.Server {
	t.Helper()

	registry := plugin.NewRegistry()
	registry.Add(func() plugin.Plugin {
		return routePlugin{name: "@devbase/plugin-test", register: routes}
	})

	options.Registry = registry
	if options.Name == "" {
		options.Name = "test-app"
	}
	if options.Logger == nil {
		options.Logger = slog.New(slog.NewTextHandler(io.Discard, nil))
	}

	application, err := server.New(context.Background(), options)
	if err != nil {
		t.Fatalf("server.New: %v", err)
	}

	return httptest.NewServer(application.Handler())
}

func get(t *testing.T, url string) int {
	t.Helper()

	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s: %v", url, err)
	}
	defer response.Body.Close()

	return response.StatusCode
}

func TestConcurrencyLimit(t *testing.T) {
	started := make(chan struct{}, 1)
	release := make(chan struct{})

	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/block", func(w http.ResponseWriter, _ *http.Request) {
			started <- struct{}{}
			<-release
			w.WriteHeader(http.StatusOK)
		})
	}, server.Options{Concurrency: 1, RateLimit: 0, Timeout: 5 * time.Second})
	defer httpServer.Close()

	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		_ = get(t, httpServer.URL+"/api/block")
	}()

	<-started

	if status := get(t, httpServer.URL+"/api/block"); status != http.StatusTooManyRequests {
		t.Fatalf("second request status = %d, want %d", status, http.StatusTooManyRequests)
	}

	if status := get(t, httpServer.URL+"/health"); status != http.StatusOK {
		t.Fatalf("/health status = %d, want %d", status, http.StatusOK)
	}

	close(release)
	wg.Wait()
}

func TestRateLimit(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/ping", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}, server.Options{Concurrency: 0, RateLimit: 2, Timeout: 5 * time.Second})
	defer httpServer.Close()

	if status := get(t, httpServer.URL+"/api/ping"); status != http.StatusOK {
		t.Fatalf("first request status = %d", status)
	}

	if status := get(t, httpServer.URL+"/api/ping"); status != http.StatusOK {
		t.Fatalf("second request status = %d", status)
	}

	if status := get(t, httpServer.URL+"/api/ping"); status != http.StatusTooManyRequests {
		t.Fatalf("third request status = %d, want %d", status, http.StatusTooManyRequests)
	}
}

func TestBodyLimit(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Post("/echo", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}, server.Options{BodyLimit: 16, Timeout: 5 * time.Second})
	defer httpServer.Close()

	response, err := http.Post(httpServer.URL+"/api/echo", "application/json", strings.NewReader(strings.Repeat("x", 64)))
	if err != nil {
		t.Fatalf("POST: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusRequestEntityTooLarge {
		t.Fatalf("status = %d, want %d", response.StatusCode, http.StatusRequestEntityTooLarge)
	}
}

func TestRecoverer(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/panic", func(http.ResponseWriter, *http.Request) {
			panic("boom")
		})
	}, server.Options{Timeout: 5 * time.Second})
	defer httpServer.Close()

	if status := get(t, httpServer.URL+"/api/panic"); status != http.StatusInternalServerError {
		t.Fatalf("panic status = %d, want %d", status, http.StatusInternalServerError)
	}

	if status := get(t, httpServer.URL+"/health"); status != http.StatusOK {
		t.Fatalf("/health after panic = %d, want %d", status, http.StatusOK)
	}
}

func TestTimeout(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/slow", func(w http.ResponseWriter, r *http.Request) {
			select {
			case <-r.Context().Done():
				return
			case <-time.After(200 * time.Millisecond):
				w.WriteHeader(http.StatusOK)
			}
		})
	}, server.Options{Timeout: 30 * time.Millisecond})
	defer httpServer.Close()

	if status := get(t, httpServer.URL+"/api/slow"); status != http.StatusGatewayTimeout {
		t.Fatalf("status = %d, want %d", status, http.StatusGatewayTimeout)
	}
}

func TestRequestIDHeader(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/ok", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}, server.Options{Timeout: 5 * time.Second})
	defer httpServer.Close()

	request, err := http.NewRequest(http.MethodGet, httpServer.URL+"/api/ok", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	request.Header.Set("X-Request-Id", "client-abc.1")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer response.Body.Close()

	if got := response.Header.Get("X-Request-Id"); got != "client-abc.1" {
		t.Fatalf("request id = %q, want the inbound id", got)
	}
}

func TestInvalidRequestIDIsReplaced(t *testing.T) {
	httpServer := testApp(t, func(router chi.Router) {
		router.Get("/ok", func(w http.ResponseWriter, _ *http.Request) {
			w.WriteHeader(http.StatusOK)
		})
	}, server.Options{Timeout: 5 * time.Second})
	defer httpServer.Close()

	request, err := http.NewRequest(http.MethodGet, httpServer.URL+"/api/ok", nil)
	if err != nil {
		t.Fatalf("new request: %v", err)
	}
	request.Header.Set("X-Request-Id", "has a space")

	response, err := http.DefaultClient.Do(request)
	if err != nil {
		t.Fatalf("GET: %v", err)
	}
	defer response.Body.Close()

	if got := response.Header.Get("X-Request-Id"); got == "" || got == "has a space" {
		t.Fatalf("request id = %q, want a generated id", got)
	}
}
