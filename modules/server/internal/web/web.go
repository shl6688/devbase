package web

import (
	"bytes"
	"embed"
	"encoding/json"
	"io/fs"
	"net/http"
	"path"
	"strings"
	"time"
)

// The embedded directory is a build artifact. A tracked placeholder
// dist/index.html keeps `go build` working on a clean checkout.
//
//go:embed all:dist
var embedded embed.FS

const (
	runtimeElementID = "devbase-runtime"
	indexFile        = "index.html"
	manifestFile     = "plugins.json"

	cacheNone      = "no-cache"
	cacheImmutable = "public, max-age=31536000, immutable"
)

// Options carries the client-readable runtime values injected into index.html.
// Never put secrets or server-only configuration here.
type Options struct {
	AppName     string
	AppVersion  string
	Environment string
}

// Handler serves the embedded assets on their own, without an API handler.
func Handler(options Options) http.Handler {
	return newHandler(http.NotFoundHandler(), distFS(), options)
}

// Wrap serves the embedded assets and delegates /health and /api/* to api.
func Wrap(api http.Handler, options Options) http.Handler {
	if api == nil {
		api = http.NotFoundHandler()
	}

	return newHandler(api, distFS(), options)
}

func distFS() fs.FS {
	sub, err := fs.Sub(embedded, "dist")
	if err != nil {
		panic("web: embedded dist: " + err.Error())
	}

	return sub
}

type handler struct {
	api   http.Handler
	dist  fs.FS
	index []byte
}

func newHandler(api http.Handler, dist fs.FS, options Options) http.Handler {
	return &handler{
		api:   api,
		dist:  dist,
		index: renderIndex(dist, options),
	}
}

func (h *handler) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	requestPath := r.URL.Path

	if requestPath == "/health" || requestPath == "/api" || strings.HasPrefix(requestPath, "/api/") {
		h.api.ServeHTTP(w, r)
		return
	}

	if strings.Contains(requestPath, "..") || strings.Contains(requestPath, "\\") {
		notFound(w)
		return
	}

	switch {
	case requestPath == "/plugins.json":
		h.serveManifest(w, r)
		return
	case strings.HasPrefix(requestPath, "/plugins/"):
		h.serveFile(w, r, strings.TrimPrefix(requestPath, "/"), cacheNone)
		return
	case strings.HasPrefix(requestPath, "/assets/"):
		h.serveFile(w, r, strings.TrimPrefix(requestPath, "/"), cacheImmutable)
		return
	}

	if name := strings.TrimPrefix(path.Clean("/"+requestPath), "/"); name != "" && name != "." {
		if info, err := fs.Stat(h.dist, name); err == nil && !info.IsDir() {
			h.serveFile(w, r, name, cacheNone)
			return
		}
	}

	// SPA fallback: only for document requests without a file extension, so a
	// missing asset stays a 404 instead of returning HTML.
	if r.Method != http.MethodGet && r.Method != http.MethodHead {
		notFound(w)
		return
	}

	if path.Ext(requestPath) != "" {
		notFound(w)
		return
	}

	h.serveIndex(w, r)
}

// serveManifest serves the built plugin manifest. Until the plugin build step
// exists, an empty manifest is served so clients always get valid JSON.
func (h *handler) serveManifest(w http.ResponseWriter, r *http.Request) {
	if data, err := fs.ReadFile(h.dist, manifestFile); err == nil {
		writeFile(w, r, manifestFile, data, cacheNone)
		return
	}

	writeFile(w, r, manifestFile, []byte(`{"version":1,"plugins":[]}`), cacheNone)
}

func (h *handler) serveFile(w http.ResponseWriter, r *http.Request, name string, cacheControl string) {
	data, err := fs.ReadFile(h.dist, name)
	if err != nil {
		notFound(w)
		return
	}

	writeFile(w, r, name, data, cacheControl)
}

func (h *handler) serveIndex(w http.ResponseWriter, r *http.Request) {
	writeFile(w, r, indexFile, h.index, cacheNone)
}

func writeFile(w http.ResponseWriter, r *http.Request, name string, data []byte, cacheControl string) {
	w.Header().Set("cache-control", cacheControl)
	w.Header().Set("x-content-type-options", "nosniff")

	http.ServeContent(w, r, name, time.Time{}, bytes.NewReader(data))
}

func renderIndex(dist fs.FS, options Options) []byte {
	raw, err := fs.ReadFile(dist, indexFile)
	if err != nil {
		return []byte("<!doctype html><title>devbase</title><p>index.html is missing from the embedded assets.</p>")
	}

	config := map[string]string{}
	if options.AppName != "" {
		config["app.name"] = options.AppName
	}
	if options.AppVersion != "" {
		config["app.version"] = options.AppVersion
	}
	if options.Environment != "" {
		config["app.environment"] = options.Environment
	}

	payload, err := json.Marshal(struct {
		Version int               `json:"version"`
		Config  map[string]string `json:"config"`
		Public  map[string]string `json:"public"`
	}{
		Version: 1,
		Config:  config,
		Public: map[string]string{
			"apiBasePath":     "/api",
			"pluginsManifest": "/plugins.json",
		},
	})
	if err != nil {
		return raw
	}

	tag := `<script id="` + runtimeElementID + `" type="application/json">` + string(payload) + `</script>`

	html := string(raw)
	if index := strings.Index(html, `<script type="module"`); index >= 0 {
		return []byte(html[:index] + tag + "\n" + html[index:])
	}

	if index := strings.Index(html, `</head>`); index >= 0 {
		return []byte(html[:index] + tag + html[index:])
	}

	return []byte(tag + html)
}

func notFound(w http.ResponseWriter) {
	http.Error(w, http.StatusText(http.StatusNotFound), http.StatusNotFound)
}
