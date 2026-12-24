package errors

import (
	"encoding/json"
	stderrors "errors"
	"fmt"
	"net/http"
	"strings"
	"testing"
)

func TestConstructors(t *testing.T) {
	tests := []struct {
		name    string
		err     *Error
		status  int
		code    string
		message string
		target  string
	}{
		{
			name:    "unauthorized",
			err:     Unauthorized(""),
			status:  http.StatusUnauthorized,
			code:    CodeUnauthorized,
			message: "Unauthorized",
		},
		{
			name:    "forbidden",
			err:     Forbidden("tunnel", "access denied"),
			status:  http.StatusForbidden,
			code:    CodeForbidden,
			message: "access denied",
			target:  "tunnel",
		},
		{
			name:    "not found",
			err:     NotFound("tunnelId", "tunnel not found"),
			status:  http.StatusNotFound,
			code:    CodeNotFound,
			message: "tunnel not found",
			target:  "tunnelId",
		},
		{
			name:    "conflict",
			err:     Conflict("name", "name already exists"),
			status:  http.StatusConflict,
			code:    CodeConflict,
			message: "name already exists",
			target:  "name",
		},
		{
			name:    "precondition failed",
			err:     PreconditionFailed("etag", "stale version"),
			status:  http.StatusPreconditionFailed,
			code:    CodePreconditionFailed,
			message: "stale version",
			target:  "etag",
		},
		{
			name:    "too many requests",
			err:     TooManyRequests("quota exhausted"),
			status:  http.StatusTooManyRequests,
			code:    CodeTooManyRequests,
			message: "quota exhausted",
		},
		{
			name:    "internal",
			err:     InternalServerError(nil),
			status:  http.StatusInternalServerError,
			code:    CodeInternalServerError,
			message: "internal error",
		},
		{
			name:    "unavailable",
			err:     ServiceUnavailable(nil),
			status:  http.StatusServiceUnavailable,
			code:    CodeServiceUnavailable,
			message: "service temporarily unavailable",
		},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			if test.err.Status != test.status {
				t.Fatalf("Status = %d, want %d", test.err.Status, test.status)
			}
			if test.err.Code != test.code {
				t.Fatalf("Code = %q, want %q", test.err.Code, test.code)
			}
			if test.err.Message != test.message {
				t.Fatalf("Message = %q, want %q", test.err.Message, test.message)
			}
			if test.err.Target != test.target {
				t.Fatalf("Target = %q, want %q", test.err.Target, test.target)
			}
		})
	}
}

func TestInvalidArgumentCarriesDetail(t *testing.T) {
	err := InvalidArgument("name", "must not be empty")

	if err.Status != http.StatusBadRequest {
		t.Fatalf("Status = %d, want %d", err.Status, http.StatusBadRequest)
	}
	if err.Code != CodeInvalidArgument {
		t.Fatalf("Code = %q, want %q", err.Code, CodeInvalidArgument)
	}
	if err.Message != "request validation failed" {
		t.Fatalf("Message = %q, want the generic validation message", err.Message)
	}
	if len(err.Details) != 1 {
		t.Fatalf("len(Details) = %d, want 1", len(err.Details))
	}

	detail := err.Details[0]
	if detail.Code != CodeInvalidArgument || detail.Target != "name" || detail.Message != "must not be empty" {
		t.Fatalf("Details[0] = %+v, want the field failure", detail)
	}
}

func TestNewDefaultsEmptyMessage(t *testing.T) {
	err := New(http.StatusBadRequest, "CustomCode", "")
	if err.Message != http.StatusText(http.StatusBadRequest) {
		t.Fatalf("Message = %q, want %q", err.Message, http.StatusText(http.StatusBadRequest))
	}
}

func TestWrapPreservesCause(t *testing.T) {
	cause := stderrors.New("query failed")
	err := Wrap(cause, http.StatusServiceUnavailable, CodeServiceUnavailable, "service temporarily unavailable")

	if !stderrors.Is(err, cause) {
		t.Fatal("errors.Is(err, cause) = false, want true")
	}
	if !strings.Contains(err.Error(), "query failed") {
		t.Fatalf("Error() = %q, want it to mention the cause", err.Error())
	}

	found, ok := As(fmt.Errorf("handler: %w", err))
	if !ok {
		t.Fatal("As(wrapped) = false, want true")
	}
	if found != err {
		t.Fatal("As(wrapped) did not return the original *Error")
	}
}

func TestWrapNilCause(t *testing.T) {
	err := Wrap(nil, http.StatusConflict, CodeConflict, "already exists")

	if err == nil {
		t.Fatal("Wrap(nil, ...) = nil, want an error")
	}
	if stderrors.Unwrap(err) != nil {
		t.Fatal("Unwrap() != nil, want no wrapped cause")
	}
}

func TestFromErrorFallsBackToInternal(t *testing.T) {
	cause := stderrors.New("connection refused")
	err := FromError(cause)

	if err.Status != http.StatusInternalServerError {
		t.Fatalf("Status = %d, want 500", err.Status)
	}
	if err.Code != CodeInternalServerError {
		t.Fatalf("Code = %q, want %q", err.Code, CodeInternalServerError)
	}
	if !stderrors.Is(err, cause) {
		t.Fatal("errors.Is(err, cause) = false, want the cause to be kept")
	}

	payload, marshalErr := json.Marshal(err.Response())
	if marshalErr != nil {
		t.Fatalf("json.Marshal() error = %v", marshalErr)
	}
	if strings.Contains(string(payload), "connection refused") {
		t.Fatalf("response %s leaked the internal cause", payload)
	}
}

func TestFromErrorFindsTypedErrorInJoinedChain(t *testing.T) {
	appError := NotFound("tunnel", "tunnel not found")
	joined := stderrors.Join(stderrors.New("other failure"), appError)

	found, ok := As(joined)
	if !ok || found != appError {
		t.Fatal("As(joined) did not find the typed error")
	}

	if got := FromError(joined); got != appError {
		t.Fatal("FromError(joined) did not return the typed error")
	}
}

func TestAsIgnoresTypedNil(t *testing.T) {
	var typedNil *Error
	var err error = typedNil

	if found, ok := As(err); ok || found != nil {
		t.Fatalf("As(typed nil) = (%v, %v), want (nil, false)", found, ok)
	}

	appError := FromError(err)
	if appError.Status != http.StatusInternalServerError {
		t.Fatalf("FromError(typed nil).Status = %d, want 500", appError.Status)
	}
}

func TestStatusAndCodeHelpers(t *testing.T) {
	appError := Forbidden("tunnel", "access denied")

	if got := StatusCode(appError); got != http.StatusForbidden {
		t.Fatalf("StatusCode(typed) = %d, want 403", got)
	}
	if got := StatusCode(stderrors.New("boom")); got != http.StatusInternalServerError {
		t.Fatalf("StatusCode(untyped) = %d, want 500", got)
	}
	if got := StatusCode(nil); got != http.StatusOK {
		t.Fatalf("StatusCode(nil) = %d, want 200", got)
	}

	if got := CodeOf(appError); got != CodeForbidden {
		t.Fatalf("CodeOf(typed) = %q, want %q", got, CodeForbidden)
	}
	if got := CodeOf(stderrors.New("boom")); got != CodeInternalServerError {
		t.Fatalf("CodeOf(untyped) = %q, want %q", got, CodeInternalServerError)
	}
	if got := CodeOf(nil); got != "" {
		t.Fatalf("CodeOf(nil) = %q, want empty", got)
	}

	if !HasCode(fmt.Errorf("wrapped: %w", appError), CodeForbidden) {
		t.Fatal("HasCode(wrapped) = false, want true")
	}
	if HasCode(stderrors.New("boom"), CodeInternalServerError) {
		t.Fatal("HasCode(untyped) = true, want false")
	}
}

func TestResponseJSON(t *testing.T) {
	payload, err := json.Marshal(InvalidArgument("name", "must not be empty").Response())
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	want := `{"error":{"code":"InvalidArgument","message":"request validation failed","details":[{"code":"InvalidArgument","target":"name","message":"must not be empty"}]}}`
	if string(payload) != want {
		t.Fatalf("response = %s, want %s", payload, want)
	}
}

func TestResponseOmitsEmptyFields(t *testing.T) {
	payload, err := json.Marshal(NotFound("", "tunnel not found").Response())
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	want := `{"error":{"code":"NotFound","message":"tunnel not found"}}`
	if string(payload) != want {
		t.Fatalf("response = %s, want %s", payload, want)
	}
}

func TestResponseNeverSerializesStatusOrCause(t *testing.T) {
	payload, err := json.Marshal(InternalServerError(stderrors.New("secret detail")).Response())
	if err != nil {
		t.Fatalf("json.Marshal() error = %v", err)
	}

	for _, unwanted := range []string{"status", "Status", "secret detail"} {
		if strings.Contains(string(payload), unwanted) {
			t.Fatalf("response %s contains %q", payload, unwanted)
		}
	}
}
