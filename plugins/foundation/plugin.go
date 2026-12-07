package foundation

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"

	"github.com/shl6688/devbase/modules/kernel/plugin"
)

// Plugin is the reference implementation of a dual-end DevBase plugin.
//
// It mirrors the role of NocoBase's "foundation" plugin: the admin entry point
// that shows which plugins are installed. The Go side serves the list, the
// client side (ui/src/plugins/foundation) renders it inside a host slot.
type Plugin struct{}

const version = "0.1.0"

func New() plugin.Plugin {
	return &Plugin{}
}

func (p *Plugin) Manifest() plugin.Manifest {
	return plugin.Manifest{
		Name:        "@devbase/plugin-foundation",
		DisplayName: "Foundation",
		Version:     version,
		Description: "Lists installed plugins; the entry point of the plugin ecosystem.",
		Capabilities: []string{
			"http.route",
			"client.slot",
		},
	}
}

func (p *Plugin) Register(ctx context.Context, runtime *plugin.Runtime) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if runtime.Router == nil {
		return errors.New("foundation: runtime router is required")
	}

	runtime.Router.Get("/foundation/plugins", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("content-type", "application/json; charset=utf-8")

		manifests := runtime.Manifests

		_ = json.NewEncoder(w).Encode(map[string]any{
			"plugins": manifests,
			"count":   len(manifests),
		})
	})

	return nil
}
