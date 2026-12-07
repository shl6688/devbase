package server_test

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/shl6688/devbase/modules/kernel/plugin"
	server "github.com/shl6688/devbase/modules/server"
)

type fakePlugin struct{}

func (fakePlugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:        "@devbase/plugin-fake",
		DisplayName: "Fake",
		Version:     "0.0.1",
	}
}

func (fakePlugin) Register(_ context.Context, runtime *plugin.Runtime) error {
	runtime.Router.Get("/fake", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json")
		_, _ = w.Write([]byte(`{"ok":true}`))
	})

	return nil
}

func TestAppMountsPlugins(t *testing.T) {
	registry := plugin.NewRegistry()
	registry.Add(func() plugin.Plugin { return fakePlugin{} })

	logger := slog.New(slog.NewTextHandler(io.Discard, nil))

	application, err := server.New(context.Background(), server.Options{
		Name:     "test-app",
		Version:  "0.0.1",
		Registry: registry,
		Logger:   logger,
		Config:   map[string]string{"app.name": "test-app"},
	})
	if err != nil {
		t.Fatalf("app.New returned error: %v", err)
	}

	server := httptest.NewServer(application.Handler())
	defer server.Close()

	health := getJSON(t, server.URL+"/health")
	if health["status"] != "ok" {
		t.Fatalf("unexpected health status: %#v", health["status"])
	}

	if health["plugins"] != float64(1) {
		t.Fatalf("expected one plugin, got %#v", health["plugins"])
	}

	plugins := getJSON(t, server.URL+"/api/plugins")
	list, ok := plugins["plugins"].([]any)
	if !ok || len(list) != 1 {
		t.Fatalf("unexpected plugin list: %#v", plugins["plugins"])
	}

	response, err := http.Get(server.URL + "/api/fake")
	if err != nil {
		t.Fatalf("GET /api/fake failed: %v", err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("expected 200 from plugin route, got %d", response.StatusCode)
	}

	if origin := response.Header.Get("access-control-allow-origin"); origin == "" {
		t.Fatal("expected CORS header on plugin response")
	}
}

func getJSON(t *testing.T, url string) map[string]any {
	t.Helper()

	response, err := http.Get(url)
	if err != nil {
		t.Fatalf("GET %s failed: %v", url, err)
	}
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		t.Fatalf("GET %s returned %d", url, response.StatusCode)
	}

	var body map[string]any
	if err := json.NewDecoder(response.Body).Decode(&body); err != nil {
		t.Fatalf("decode %s: %v", url, err)
	}

	return body
}
