package plugin

import (
	"context"
	"log/slog"

	"github.com/go-chi/chi/v5"
)

// Manifest is the runtime metadata a plugin exposes to the host.
type Manifest struct {
	Name         string   `json:"name"`
	DisplayName  string   `json:"displayName"`
	Version      string   `json:"version"`
	Description  string   `json:"description,omitempty"`
	Capabilities []string `json:"capabilities,omitempty"`
}

// Runtime contains the host services made available to a plugin.
type Runtime struct {
	Logger     *slog.Logger
	Router     chi.Router
	Config     map[string]string
	AppName    string
	AppVersion string

	// Manifests is the snapshot of every registered plugin. The host fills it
	// after all plugins have registered, so a handler registered earlier still
	// sees the complete list when it runs.
	Manifests []Manifest
}

// Plugin is the server-side contract for every DevBase plugin.
type Plugin interface {
	Manifest() Manifest
	Register(ctx context.Context, runtime *Runtime) error
}

// Factory creates a fresh plugin instance during application bootstrap.
type Factory func() Plugin
