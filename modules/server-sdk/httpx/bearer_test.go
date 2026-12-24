package httpx

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
)

type contextKey struct{}

func TestBearer(t *testing.T) {
	authenticate := func(ctx context.Context, token string) (context.Context, error) {
		if token == "good" {
			return context.WithValue(ctx, contextKey{}, "alice"), nil
		}
		if token == "boom" {
			return nil, errors.New("database unavailable")
		}
		return nil, apperr.Unauthorized("invalid or expired bearer token")
	}

	protected := Bearer(authenticate, nil)(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if got, _ := r.Context().Value(contextKey{}).(string); got != "alice" {
			t.Errorf("context user = %q, want alice", got)
		}
		w.WriteHeader(http.StatusNoContent)
	}))

	serve := func(header string) *httptest.ResponseRecorder {
		request := httptest.NewRequestWithContext(t.Context(), http.MethodGet, "/api/tasks", nil)
		if header != "" {
			request.Header.Set("Authorization", header)
		}
		recorder := httptest.NewRecorder()
		protected.ServeHTTP(recorder, request)
		return recorder
	}

	if recorder := serve("Bearer good"); recorder.Code != http.StatusNoContent {
		t.Fatalf("valid token status = %d, want 204", recorder.Code)
	}

	for name, header := range map[string]string{
		"missing":   "",
		"no bearer": "good",
		"bad token": "Bearer bad",
	} {
		t.Run(name, func(t *testing.T) {
			recorder := serve(header)
			if recorder.Code != http.StatusUnauthorized {
				t.Fatalf("status = %d, want 401", recorder.Code)
			}
			if code := errorCode(t, recorder); code != apperr.CodeUnauthorized {
				t.Fatalf("error code = %q, want %q", code, apperr.CodeUnauthorized)
			}
		})
	}

	internal := serve("Bearer boom")
	if internal.Code != http.StatusInternalServerError {
		t.Fatalf("internal error status = %d, want 500", internal.Code)
	}
	if code := errorCode(t, internal); code != apperr.CodeInternalServerError {
		t.Fatalf("internal error code = %q, want %q", code, apperr.CodeInternalServerError)
	}
}

func errorCode(t *testing.T, recorder *httptest.ResponseRecorder) string {
	t.Helper()

	var response apperr.Response
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("decode error response %q: %v", recorder.Body.String(), err)
	}

	return response.Error.Code
}
