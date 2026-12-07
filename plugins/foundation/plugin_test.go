package foundation_test

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/go-chi/chi/v5"
	"github.com/shl6688/devbase/modules/kernel/plugin"
	foundation "github.com/shl6688/devbase/plugins/foundation"
)

func TestPluginsRoute(t *testing.T) {
	router := chi.NewRouter()

	runtime := &plugin.Runtime{
		Router: router,
		Manifests: []plugin.Manifest{
			{Name: "@devbase/plugin-foundation", Version: "0.1.0"},
			{Name: "@devbase/plugin-other", Version: "0.2.0"},
		},
	}

	instance := foundation.New()

	if err := instance.Register(context.Background(), runtime); err != nil {
		t.Fatalf("register: %v", err)
	}

	recorder := httptest.NewRecorder()
	request := httptest.NewRequest(http.MethodGet, "/foundation/plugins", nil)
	router.ServeHTTP(recorder, request)

	if recorder.Code != http.StatusOK {
		t.Fatalf("status = %d, want %d", recorder.Code, http.StatusOK)
	}

	var body struct {
		Plugins []plugin.Manifest `json:"plugins"`
		Count   int               `json:"count"`
	}

	if err := json.Unmarshal(recorder.Body.Bytes(), &body); err != nil {
		t.Fatalf("decode: %v", err)
	}

	if body.Count != 2 {
		t.Fatalf("count = %d, want 2", body.Count)
	}

	if len(body.Plugins) != 2 || body.Plugins[0].Name != "@devbase/plugin-foundation" {
		t.Fatalf("unexpected plugins: %+v", body.Plugins)
	}
}

func TestRegisterWithoutRouter(t *testing.T) {
	instance := foundation.New()

	if err := instance.Register(context.Background(), &plugin.Runtime{}); err == nil {
		t.Fatal("expected error when runtime router is nil")
	}
}
