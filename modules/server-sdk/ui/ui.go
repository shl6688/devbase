// Package ui serves the built frontend from disk.
//
// The build is not embedded: Resolve plans the directory and Handler serves it,
// so a UI rebuild needs no backend rebuild.
package ui

import (
	"fmt"
	"io/fs"
	"net/http"
	"os"
	"path"
	"path/filepath"
	"strings"
)

// buildLayouts lists candidate builds in search order. Each is checked for
// index.html so the source tree's ui/ is not mistaken for a build.
var buildLayouts = []string{
	filepath.Join("ui", "index.html"),
	filepath.Join("ui", "ui-example", "dist", "index.html"),
}

// maxAncestors bounds how far find walks up from a base directory.
const maxAncestors = 5

// Resolve returns the directory of the built frontend. explicit (UI_DIR) wins
// and must contain index.html. Otherwise the first existing layout wins; empty
// layouts means buildLayouts. ok=false means nothing has been built.
func Resolve(explicit string, layouts ...string) (dir string, ok bool, err error) {
	if explicit != "" {
		abs, err := filepath.Abs(explicit)
		if err != nil {
			return "", false, fmt.Errorf("ui: resolve %q: %w", explicit, err)
		}
		if _, err := os.Stat(filepath.Join(abs, "index.html")); err != nil {
			return "", false, fmt.Errorf("ui: %q does not contain index.html: %w", explicit, err)
		}
		return abs, true, nil
	}

	if len(layouts) == 0 {
		layouts = buildLayouts
	}
	for _, layout := range layouts {
		if found, ok := find(layout); ok {
			return filepath.Dir(found), true, nil
		}
	}

	return "", false, nil
}

// find resolves rel against the working directory and its ancestors, then the
// executable's directory and its ancestors. rel may be absolute; the first
// existing match is returned as an absolute path.
func find(rel string) (string, bool) {
	if rel == "" {
		return "", false
	}

	if filepath.IsAbs(rel) {
		if _, err := os.Stat(rel); err == nil {
			return filepath.Clean(rel), true
		}
		return "", false
	}

	bases := append(ancestors(workingDir()), ancestors(executableDir())...)
	for _, base := range bases {
		candidate := filepath.Join(base, rel)
		if _, err := os.Stat(candidate); err == nil {
			return candidate, true
		}
	}

	return "", false
}

// ancestors returns dir and up to maxAncestors-1 parents, stopping at the
// filesystem root.
func ancestors(dir string) []string {
	if dir == "" {
		return nil
	}

	dirs := make([]string, 0, maxAncestors)
	for range maxAncestors {
		dirs = append(dirs, dir)

		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}

	return dirs
}

func workingDir() string {
	dir, err := os.Getwd()
	if err != nil {
		return ""
	}
	return dir
}

func executableDir() string {
	exe, err := os.Executable()
	if err != nil {
		return ""
	}
	if resolved, err := filepath.EvalSymlinks(exe); err == nil {
		exe = resolved
	}
	if abs, err := filepath.Abs(exe); err == nil {
		exe = abs
	}
	return filepath.Dir(exe)
}

// Handler serves root as a static site. assets/ is cached immutably because
// Vite fingerprints it; other files are revalidated. Unknown extensionless
// paths return index.html for client-side routes.
func Handler(root string) http.Handler {
	return &handler{
		fsys:  os.DirFS(root),
		files: http.FileServerFS(os.DirFS(root)),
	}
}

type handler struct {
	fsys  fs.FS
	files http.Handler
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		w.Header().Set("Allow", "GET, HEAD")
		http.Error(w, http.StatusText(http.StatusMethodNotAllowed), http.StatusMethodNotAllowed)
		return
	}

	name := strings.TrimPrefix(path.Clean("/"+r.URL.Path), "/")
	if name != "" {
		if info, err := fs.Stat(h.fsys, name); err == nil && !info.IsDir() {
			setFileHeaders(w, name)
			h.files.ServeHTTP(w, r)
			return
		}
	}

	// A missing path with an extension is a missing asset, not a client route.
	if path.Ext(name) != "" {
		http.NotFound(w, r)
		return
	}

	w.Header().Set("Cache-Control", "no-cache")
	w.Header().Set("X-Content-Type-Options", "nosniff")
	http.ServeFileFS(w, r, h.fsys, "index.html")
}

func setFileHeaders(w http.ResponseWriter, name string) {
	w.Header().Set("X-Content-Type-Options", "nosniff")
	if strings.HasPrefix(name, "assets/") {
		w.Header().Set("Cache-Control", "public, max-age=31536000, immutable")
		return
	}
	w.Header().Set("Cache-Control", "no-cache")
}
