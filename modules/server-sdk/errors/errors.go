// Package errors defines the API error contract shared by the service and its
// clients.
//
// An Error pairs a stable, machine-readable code with the HTTP status to return
// and a human-readable message. Response renders the error wrapper the REST API
// returns, following the Microsoft REST API Guidelines / Azure Resource Manager
// error shape:
//
//	{"error":{"code":"...","message":"...","target":"...","details":[...]}}
//
// Clients branch on Code, never on Message, and can recover the typed error
// from a wrapped chain with As or FromError. Codes are part of the public API:
// add a code for a new failure mode instead of reusing an unrelated one.
//
// Import it as apperr so it does not shadow the standard library:
//
//	import apperr "github.com/shl6688/devbase/modules/server-sdk/errors"
package errors

import (
	stderrors "errors"
	"fmt"
	"net/http"
)

// Canonical codes for the generic failures an HTTP handler can produce.
// Domain packages may define their own stable codes for narrower failures.
const (
	CodeInvalidArgument     = "InvalidArgument"
	CodeUnauthorized        = "Unauthorized"
	CodeForbidden           = "Forbidden"
	CodeNotFound            = "NotFound"
	CodeConflict            = "Conflict"
	CodePreconditionFailed  = "PreconditionFailed"
	CodeTooManyRequests     = "TooManyRequests"
	CodeInternalServerError = "InternalServerError"
	CodeServiceUnavailable  = "ServiceUnavailable"
)

// Detail is one item of Error.Details, typically one failed field of a
// request. The API spec marks target as required on a detail, so it is
// serialized even when empty.
type Detail struct {
	Code    string `json:"code"`
	Target  string `json:"target"`
	Message string `json:"message"`
}

// Error is a service failure with a stable API code. Status is the HTTP status
// the API returns; it and the wrapped cause are never serialized, so an
// internal failure cannot leak into the response body.
type Error struct {
	Status  int      `json:"-"`
	Code    string   `json:"code"`
	Message string   `json:"message"`
	Target  string   `json:"target,omitempty"`
	Details []Detail `json:"details,omitempty"`

	cause error
}

// Response is the error wrapper the REST API returns for every failure:
//
//	{"error": {...}}
//
// Marshal it with the matching HTTP status, usually via Error.Response.
type Response struct {
	Error Error `json:"error"`
}

var _ error = (*Error)(nil)

// New builds an Error with an explicit status and code. An empty message is
// replaced with the standard text for the status, so the body always carries
// the fields the API contract requires.
func New(status int, code, message string) *Error {
	if message == "" {
		message = http.StatusText(status)
	}

	return &Error{Status: status, Code: code, Message: message}
}

// Newf is New with a formatted message.
func Newf(status int, code, format string, args ...any) *Error {
	return New(status, code, fmt.Sprintf(format, args...))
}

// Wrap attaches cause to a new Error. A nil cause produces the same error
// without a wrapped cause.
func Wrap(cause error, status int, code, message string) *Error {
	appError := New(status, code, message)
	appError.cause = cause
	return appError
}

// Wrapf is Wrap with a formatted message.
func Wrapf(cause error, status int, code, format string, args ...any) *Error {
	return Wrap(cause, status, code, fmt.Sprintf(format, args...))
}

// InvalidArgument reports a failed request field. The top-level message stays
// generic so the API response is stable; Details carries the field-specific
// text.
func InvalidArgument(target, message string) *Error {
	return &Error{
		Status:  http.StatusBadRequest,
		Code:    CodeInvalidArgument,
		Message: "request validation failed",
		Details: []Detail{{
			Code:    CodeInvalidArgument,
			Target:  target,
			Message: message,
		}},
	}
}

// Unauthorized reports a missing or rejected credential.
func Unauthorized(message string) *Error {
	return New(http.StatusUnauthorized, CodeUnauthorized, message)
}

// Forbidden reports an authenticated caller without access to the target.
func Forbidden(target, message string) *Error {
	appError := New(http.StatusForbidden, CodeForbidden, message)
	appError.Target = target
	return appError
}

// NotFound reports a missing resource.
func NotFound(target, message string) *Error {
	appError := New(http.StatusNotFound, CodeNotFound, message)
	appError.Target = target
	return appError
}

// Conflict reports a resource that already exists or is in the wrong state.
func Conflict(target, message string) *Error {
	appError := New(http.StatusConflict, CodeConflict, message)
	appError.Target = target
	return appError
}

// PreconditionFailed reports a failed If-Match or optimistic-concurrency check.
func PreconditionFailed(target, message string) *Error {
	appError := New(http.StatusPreconditionFailed, CodePreconditionFailed, message)
	appError.Target = target
	return appError
}

// TooManyRequests reports a rate limit or quota rejection.
func TooManyRequests(message string) *Error {
	return New(http.StatusTooManyRequests, CodeTooManyRequests, message)
}

// InternalServerError reports an unexpected failure. The cause is kept for
// logs only; the client sees a generic message.
func InternalServerError(cause error) *Error {
	appError := New(http.StatusInternalServerError, CodeInternalServerError, "internal error")
	appError.cause = cause
	return appError
}

// ServiceUnavailable reports a temporarily unavailable dependency. The cause
// is kept for logs only; the client sees a generic message.
func ServiceUnavailable(cause error) *Error {
	appError := New(http.StatusServiceUnavailable, CodeServiceUnavailable, "service temporarily unavailable")
	appError.cause = cause
	return appError
}

// Error implements error. The code and cause are included so logs identify the
// failure without a second lookup.
func (e *Error) Error() string {
	if e == nil {
		return "<nil>"
	}

	message := e.Message
	if message == "" {
		message = "error"
	}

	if e.Code != "" {
		message = e.Code + ": " + message
	}

	if e.Target != "" {
		message += " (target " + e.Target + ")"
	}

	if e.cause != nil {
		message += ": " + e.cause.Error()
	}

	return message
}

// Unwrap exposes the wrapped cause to the standard errors chain.
func (e *Error) Unwrap() error { return e.cause }

// Response returns e in the API error wrapper, safe to serialize to a client.
func (e *Error) Response() Response {
	if e == nil {
		return Response{}
	}

	return Response{Error: *e}
}

// As returns the first *Error in err's chain.
func As(err error) (*Error, bool) {
	var appError *Error
	// errors.As also matches a typed nil *Error; treat that as no app error so
	// callers never receive a nil value with ok == true.
	if stderrors.As(err, &appError) && appError != nil {
		return appError, true
	}

	return nil, false
}

// FromError returns the *Error in err's chain, or a generic internal error
// carrying err when the chain has none. A nil err also yields an internal
// error, which keeps a handler that forgot to check for nil from writing an
// empty error wrapper.
func FromError(err error) *Error {
	if appError, ok := As(err); ok {
		return appError
	}

	return InternalServerError(err)
}

// StatusCode returns the HTTP status for err: 200 for a nil error, the
// Error.Status for a typed error, and 500 otherwise.
func StatusCode(err error) int {
	if err == nil {
		return http.StatusOK
	}

	return FromError(err).Status
}

// CodeOf returns the API code for err: empty for a nil error and the generic
// internal code for an untyped error.
func CodeOf(err error) string {
	if err == nil {
		return ""
	}

	return FromError(err).Code
}

// HasCode reports whether err's chain contains an *Error with code. An untyped
// error does not match, even when code is CodeInternalServerError.
func HasCode(err error, code string) bool {
	appError, ok := As(err)
	return ok && appError.Code == code
}
