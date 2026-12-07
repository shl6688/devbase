package server

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
	"github.com/go-chi/httprate"
	"github.com/shl6688/devbase/modules/kernel/plugin"
)

const defaultCORSOrigin = "http://127.0.0.1:5173"

const (
	defaultConcurrency = 64
	defaultTimeout     = 15 * time.Second
	defaultBodyLimit   = 1 << 20
	defaultRateLimit   = 600
)

type Options struct {
	Name       string
	Version    string
	Registry   *plugin.Registry
	Logger     *slog.Logger
	Config     map[string]string
	CORSOrigin string

	// Reliability limits. Zero disables the concurrency or rate limit.
	Concurrency int
	Timeout     time.Duration
	BodyLimit   int64
	RateLimit   int
}

type App struct {
	name       string
	version    string
	logger     *slog.Logger
	corsOrigin string
	root       chi.Router
	handler    http.Handler
	manifests  []plugin.Manifest
}

func New(ctx context.Context, options Options) (*App, error) {
	if options.Registry == nil {
		return nil, errors.New("server: plugin registry is required")
	}

	if options.Name == "" {
		options.Name = "devbase"
	}

	if options.Version == "" {
		options.Version = "0.0.0"
	}

	if options.Logger == nil {
		options.Logger = slog.Default()
	}

	if options.CORSOrigin == "" {
		options.CORSOrigin = defaultCORSOrigin
	}

	if options.Concurrency < 0 {
		options.Concurrency = defaultConcurrency
	}

	if options.Timeout <= 0 {
		options.Timeout = defaultTimeout
	}

	if options.BodyLimit <= 0 {
		options.BodyLimit = defaultBodyLimit
	}

	if options.RateLimit < 0 {
		options.RateLimit = defaultRateLimit
	}

	application := &App{
		name:       options.Name,
		version:    options.Version,
		logger:     options.Logger,
		corsOrigin: options.CORSOrigin,
		manifests:  make([]plugin.Manifest, 0),
	}

	root := chi.NewRouter()
	root.Use(sanitizeRequestID)
	root.Use(middleware.RequestID)
	root.Use(echoRequestID)
	root.Use(middleware.Recoverer)
	root.Use(middleware.ClientIPFromRemoteAddr)
	root.Use(application.accessLog)
	root.Get("/health", application.handleHealth)

	api := chi.NewRouter()
	api.Use(middleware.NoCache)

	if options.RateLimit > 0 {
		api.Use(httprate.LimitBy(options.RateLimit, time.Minute, keyByClientIP))
	}

	if options.Concurrency > 0 {
		api.Use(middleware.Throttle(options.Concurrency))
	}

	api.Use(middleware.Timeout(options.Timeout))
	api.Use(bodyLimit(options.BodyLimit))
	api.Get("/plugins", application.handlePlugins)

	runtime := &plugin.Runtime{
		Logger:     options.Logger,
		Router:     api,
		Config:     options.Config,
		AppName:    options.Name,
		AppVersion: options.Version,
	}

	seen := make(map[string]struct{})

	for _, factory := range options.Registry.Factories() {
		instance := factory()
		if instance == nil {
			return nil, errors.New("server: plugin factory returned nil")
		}

		manifest := instance.Manifest()
		if manifest.Name == "" {
			return nil, errors.New("server: plugin manifest is missing a name")
		}

		if _, exists := seen[manifest.Name]; exists {
			return nil, fmt.Errorf("server: duplicate plugin %q", manifest.Name)
		}

		if err := instance.Register(ctx, runtime); err != nil {
			return nil, fmt.Errorf("server: register plugin %q: %w", manifest.Name, err)
		}

		seen[manifest.Name] = struct{}{}
		application.manifests = append(application.manifests, manifest)
	}

	// Plugin handlers are already registered, but they read this field at
	// request time, so the complete snapshot is visible once the app serves.
	runtime.Manifests = application.manifests

	root.Mount("/api", api)

	application.root = root
	application.handler = application.withMiddleware(root)

	return application, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

func (a *App) Manifests() []plugin.Manifest {
	out := make([]plugin.Manifest, len(a.manifests))
	copy(out, a.manifests)
	return out
}

// Run serves the application handler until the context is cancelled.
func (a *App) Run(ctx context.Context, address string) error {
	return a.RunWith(ctx, address, a.handler)
}

// RunWith serves handler, which usually wraps Handler() with static assets.
// A nil handler falls back to the application handler.
func (a *App) RunWith(ctx context.Context, address string, handler http.Handler) error {
	if handler == nil {
		handler = a.handler
	}

	server := &http.Server{
		Addr:              address,
		Handler:           handler,
		ReadHeaderTimeout: 5 * time.Second,
	}

	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("http server listening", "address", address, "app", a.name, "version", a.version)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()

		if err := server.Shutdown(shutdownCtx); err != nil {
			return fmt.Errorf("server: shutdown server: %w", err)
		}

		a.logger.Info("http server stopped")
		return nil
	case err := <-errCh:
		if errors.Is(err, http.ErrServerClosed) {
			return nil
		}

		return err
	}
}

type healthResponse struct {
	Status  string `json:"status"`
	App     string `json:"app"`
	Version string `json:"version"`
	Plugins int    `json:"plugins"`
	Time    string `json:"time"`
}

func (a *App) handleHealth(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, healthResponse{
		Status:  "ok",
		App:     a.name,
		Version: a.version,
		Plugins: len(a.manifests),
		Time:    time.Now().UTC().Format(time.RFC3339),
	})
}

func (a *App) handlePlugins(w http.ResponseWriter, _ *http.Request) {
	writeJSON(w, http.StatusOK, map[string]any{
		"plugins": a.manifests,
	})
}

func (a *App) accessLog(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		started := time.Now()
		next.ServeHTTP(w, r)

		a.logger.Debug("http request",
			"request_id", middleware.GetReqID(r.Context()),
			"method", r.Method,
			"path", r.URL.Path,
			"duration", time.Since(started),
		)
	})
}

func (a *App) withMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("access-control-allow-origin", a.corsOrigin)
		w.Header().Set("access-control-allow-methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
		w.Header().Set("access-control-allow-headers", "content-type,authorization")
		w.Header().Set("vary", "Origin")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}

		next.ServeHTTP(w, r)
	})
}

func bodyLimit(limit int64) func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.ContentLength > limit {
				http.Error(w, http.StatusText(http.StatusRequestEntityTooLarge), http.StatusRequestEntityTooLarge)
				return
			}

			r.Body = http.MaxBytesReader(w, r.Body, limit)
			next.ServeHTTP(w, r)
		})
	}
}

func keyByClientIP(r *http.Request) (string, error) {
	return httprate.CanonicalizeIP(middleware.GetClientIP(r.Context())), nil
}

// requestIDPattern is the accepted inbound request id shape.
var requestIDPattern = regexp.MustCompile(`^[\w\-=.]+$`)

func validRequestID(id string) bool {
	return id != "" && len(id) <= 255 && requestIDPattern.MatchString(id)
}

// sanitizeRequestID drops an invalid inbound request id so chi reuses only
// well-formed values.
func sanitizeRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if id := r.Header.Get("X-Request-Id"); id != "" && !validRequestID(id) {
			r.Header.Del("X-Request-Id")
		}

		next.ServeHTTP(w, r)
	})
}

// echoRequestID copies the resolved request id into the response headers.
func echoRequestID(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("X-Request-Id", middleware.GetReqID(r.Context()))
		next.ServeHTTP(w, r)
	})
}

func writeJSON(w http.ResponseWriter, status int, value any) {
	w.Header().Set("content-type", "application/json; charset=utf-8")
	w.WriteHeader(status)

	if err := json.NewEncoder(w).Encode(value); err != nil {
		slog.Default().Error("write json response", "error", err)
	}
}
