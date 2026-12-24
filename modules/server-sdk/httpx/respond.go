// Package httpx contains the JSON request/response helpers and the bearer
// middleware shared by the server-sdk handlers and the demo transport.
package httpx

import (
	"encoding/json"
	"errors"
	"log/slog"
	"net/http"

	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
)

// WriteJSON encodes payload with status.
func WriteJSON(logger *slog.Logger, w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	if err := json.NewEncoder(w).Encode(payload); err != nil {
		logger.Error("write response", "error", err)
	}
}

// WriteError maps err onto the server-sdk error contract and writes it. Server
// failures are logged with their cause; 4xx responses are not.
func WriteError(logger *slog.Logger, w http.ResponseWriter, err error) {
	appError := apperr.FromError(err)
	if appError.Status >= http.StatusInternalServerError {
		logger.Error("request failed", "error", err)
	}

	WriteJSON(logger, w, appError.Status, appError.Response())
}

// DecodeJSON reports its own error, including the host's request body limit,
// because http.MaxBytesReader surfaces as a generic decode failure.
func DecodeJSON(logger *slog.Logger, w http.ResponseWriter, r *http.Request, target any) bool {
	err := json.NewDecoder(r.Body).Decode(target)
	if err == nil {
		return true
	}

	var maxBytesError *http.MaxBytesError
	if errors.As(err, &maxBytesError) {
		WriteError(logger, w, apperr.InvalidArgument("body", "request body is too large"))
		return false
	}

	WriteError(logger, w, apperr.InvalidArgument("body", "request body must be a JSON object"))
	return false
}
