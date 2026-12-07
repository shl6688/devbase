// Package plugins is the application composition seam for the Go runtime.
//
// It is intentionally a normal Go file: a future `devbase plugin:sync` command
// will regenerate it from plugins/*/plugin.json. Keeping the imports explicit
// makes plugin inclusion reviewable in pull requests.
package plugins

import (
	foundation "github.com/shl6688/devbase/plugins/foundation"

	"github.com/shl6688/devbase/modules/kernel/plugin"
)

func Register(registry *plugin.Registry) {
	registry.Add(foundation.New)
}