package httpx

import (
	"context"
	"log/slog"
	"net/http"
	"strings"

	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
)

// Authenticator resolves a bearer token to the context passed to the next
// handler. Return an apperr.Error for expected failures; others become 500.
type Authenticator func(ctx context.Context, token string) (context.Context, error)

// Bearer rejects a missing token with 401, then calls authenticate and
// continues with the returned context.
func Bearer(authenticate Authenticator, logger *slog.Logger) func(http.Handler) http.Handler {
	if logger == nil {
		logger = slog.Default()
	}

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			token, ok := BearerToken(r.Header.Get("Authorization"))
			if !ok {
				WriteError(logger, w, apperr.Unauthorized("bearer token is required"))
				return
			}

			ctx, err := authenticate(r.Context(), token)
			if err != nil {
				WriteError(logger, w, err)
				return
			}

			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

// BearerToken returns the token from an Authorization header.
func BearerToken(header string) (string, bool) {
	const prefix = "Bearer "
	if len(header) < len(prefix) || !strings.EqualFold(header[:len(prefix)], prefix) {
		return "", false
	}

	token := strings.TrimSpace(header[len(prefix):])
	return token, token != ""
}
