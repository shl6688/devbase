package plugin

import (
	"context"
	"testing"
)

type fakePlugin struct{}

func (fakePlugin) Manifest() Manifest { return Manifest{Name: "fake"} }

func (fakePlugin) Register(_ context.Context, _ *Runtime) error { return nil }

func TestRegistryCopiesFactories(t *testing.T) {
	registry := NewRegistry()
	registry.Add(func() Plugin { return fakePlugin{} })

	factories := registry.Factories()
	if len(factories) != 1 {
		t.Fatalf("expected 1 factory, got %d", len(factories))
	}

	if registry.Len() != 1 {
		t.Fatalf("expected len 1, got %d", registry.Len())
	}

	factories[0] = nil
	if registry.Factories()[0] == nil {
		t.Fatal("Factories must return a copy of the slice")
	}
}
