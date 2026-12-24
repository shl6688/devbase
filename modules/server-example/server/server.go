// Package server wires the HTTP host: chi router, middleware and host routes.
package server

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	sdkui "github.com/shl6688/devbase/modules/server-sdk/ui"
)

// Server limits and timeouts. They are compile-time defaults because the
// scaffold has no per-environment tuning contract yet; change them here if a
// deployment needs a different budget.
const (
	// readHeaderTimeout bounds how long a client may take to send headers.
	readHeaderTimeout = 5 * time.Second
	// readTimeout bounds the whole request read, including the body.
	readTimeout = 15 * time.Second
	// writeTimeout bounds the whole response write.
	writeTimeout = 30 * time.Second
	// idleTimeout bounds how long a keep-alive connection may stay idle; a
	// longer idle window makes client reuse cheaper.
	idleTimeout = 120 * time.Second
	// requestTimeout cancels the request context before writeTimeout fires, so
	// handlers have time to flush a 504 instead of losing the connection.
	requestTimeout = 25 * time.Second
	// shutdownTimeout bounds how long a graceful shutdown waits for handlers.
	shutdownTimeout = 10 * time.Second

	// maxHeaderBytes bounds the request header size (net/http default is 1 MiB).
	maxHeaderBytes = 1 << 20
	// maxRequestBytes bounds the request body; larger bodies fail in the
	// handler when it reads them.
	maxRequestBytes = 1 << 20
	// maxConcurrentRequests sheds load above this many in-flight requests with
	// 503 instead of letting latency grow without bound.
	maxConcurrentRequests = 256
)

// requestIDHeader is the accepted and echoed request id header.
const requestIDHeader = "X-Request-Id"

// requestIDPattern is the accepted inbound request id shape.
var requestIDPattern = regexp.MustCompile(`^[A-Za-z0-9._=-]{1,128}$`)

// Options configures one application instance.
type Options struct {
	Name        string
	Version     string
	Environment string
	Logger      *slog.Logger
	// UIDir is the built frontend directory served for unmatched paths. Empty
	// disables static hosting.
	UIDir string
}

// App is the assembled HTTP application.
type App struct {
	name        string
	version     string
	environment string
	logger      *slog.Logger
	router      *chi.Mux
	handler     http.Handler
}

// New assembles the chi router with the host middleware and routes.
func New(options Options) (*App, error) {
	if options.Name == "" {
		options.Name = "devbase"
	}

	if options.Version == "" {
		options.Version = "0.0.0"
	}

	if options.Logger == nil {
		options.Logger = slog.Default()
	}

	application := &App{
		name:        options.Name,
		version:     options.Version,
		environment: options.Environment,
		logger:      options.Logger,
	}

	router := chi.NewRouter()
	handler := chi.Chain(
		noStore(),
		sanitizeRequestID(),
		middleware.RequestID,
		echoRequestID(),
		middleware.RequestLogger(slogLogFormatter{logger: options.Logger}),
		middleware.Recoverer,
		middleware.Timeout(requestTimeout),
		middleware.RequestSize(maxRequestBytes),
		middleware.ThrottleWithOpts(middleware.ThrottleOpts{
			Limit:      maxConcurrentRequests,
			StatusCode: http.StatusServiceUnavailable,
		}),
	).Handler(router)

	if options.UIDir != "" {
		uiHandler := sdkui.Handler(options.UIDir)
		router.NotFound(func(w http.ResponseWriter, r *http.Request) {
			// API typos stay 404 JSON-less instead of returning index.html:
			// clients should not have to parse HTML to notice a bad path.
			if strings.HasPrefix(r.URL.Path, "/api/") {
				http.NotFound(w, r)
				return
			}
			uiHandler.ServeHTTP(w, r)
		})
	}

	application.router = router
	application.handler = handler
	return application, nil
}

func (a *App) Handler() http.Handler {
	return a.handler
}

// Mount registers the routes built by register on the application router. Call
// it after New and before Run; mounted routes share the host middleware chain.
func (a *App) Mount(register func(chi.Router)) {
	register(a.router)
}

// Run serves the application until the context is cancelled.
func (a *App) Run(ctx context.Context, address string) error {
	server := &http.Server{
		Addr:              address,
		Handler:           a.handler,
		ReadHeaderTimeout: readHeaderTimeout,
		ReadTimeout:       readTimeout,
		WriteTimeout:      writeTimeout,
		IdleTimeout:       idleTimeout,
		MaxHeaderBytes:    maxHeaderBytes,
		ErrorLog:          slog.NewLogLogger(a.logger.Handler(), slog.LevelError),
	}

	errCh := make(chan error, 1)

	go func() {
		a.logger.Info("http server listening",
			"address", address,
			"app", a.name,
			"version", a.version,
			"environment", a.environment,
		)
		errCh <- server.ListenAndServe()
	}()

	select {
	case <-ctx.Done():
		shutdownCtx, cancel := context.WithTimeout(context.Background(), shutdownTimeout)
		defer cancel()

		// A stuck handler must not keep the process alive during a rollout:
		// after the graceful window, force-close what is left and exit cleanly.
		if err := server.Shutdown(shutdownCtx); err != nil {
			a.logger.Warn("http server shutdown timed out, forcing close", "error", err)
			_ = server.Close()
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

func noStore() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set("Cache-Control", "no-store")
			next.ServeHTTP(w, r)
		})
	}
}

// sanitizeRequestID drops an inbound request id that does not match the
// accepted shape, so chi's RequestID generates a fresh one instead of trusting
// client input in logs and responses.
func sanitizeRequestID() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if value := r.Header.Get(requestIDHeader); value != "" && !requestIDPattern.MatchString(value) {
				r.Header.Del(requestIDHeader)
			}
			next.ServeHTTP(w, r)
		})
	}
}

// echoRequestID writes the id chosen by chi's RequestID back to the response.
func echoRequestID() func(http.Handler) http.Handler {
	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			w.Header().Set(requestIDHeader, middleware.GetReqID(r.Context()))
			next.ServeHTTP(w, r)
		})
	}
}

// slogLogFormatter plugs chi's request logger and recoverer into slog.
type slogLogFormatter struct {
	logger *slog.Logger
}

func (f slogLogFormatter) NewLogEntry(r *http.Request) middleware.LogEntry {
	return &slogLogEntry{logger: f.logger, request: r}
}

type slogLogEntry struct {
	logger  *slog.Logger
	request *http.Request
}

func (e *slogLogEntry) Write(status, bytesWritten int, _ http.Header, elapsed time.Duration, _ any) {
	e.logger.Info("http request",
		"request_id", middleware.GetReqID(e.request.Context()),
		"method", e.request.Method,
		"path", e.request.URL.Path,
		"status", status,
		"bytes", bytesWritten,
		"duration", elapsed,
	)
}

func (e *slogLogEntry) Panic(value any, stack []byte) {
	e.logger.Error("http panic",
		"request_id", middleware.GetReqID(e.request.Context()),
		"method", e.request.Method,
		"path", e.request.URL.Path,
		"panic", value,
		"stack", string(stack),
	)
}
