// Package errors defines the canonical error codes and API error envelope
// shared by every DevLens service.
package errors

import (
	"encoding/json"
	"fmt"
)

// Code is a stable, machine-readable error code.
type Code string

const (
	CodeBadRequest        Code = "BAD_REQUEST"
	CodeUnauthorized      Code = "UNAUTHORIZED"
	CodeForbidden         Code = "FORBIDDEN"
	CodeNotFound          Code = "NOT_FOUND"
	CodeConflict          Code = "CONFLICT"
	CodeRateLimited       Code = "RATE_LIMITED"
	CodePayloadTooLarge   Code = "PAYLOAD_TOO_LARGE"
	CodeUnsupported       Code = "UNSUPPORTED"
	CodeAIDisabled        Code = "AI_DISABLED"
	CodeRepoTooLarge      Code = "REPO_TOO_LARGE"
	CodeInvalidSource     Code = "INVALID_SOURCE"
	CodeAcquireFailed     Code = "ACQUIRE_FAILED"
	CodeInvalidIRVersion  Code = "INVALID_IR_VERSION"
	CodeInternal          Code = "INTERNAL"
)

// Error is the service error type.
type Error struct {
	Code    Code   `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
	Err     error  `json:"-"`
}

func (e *Error) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	return fmt.Sprintf("%s: %s", e.Code, e.Message)
}

func (e *Error) Unwrap() error { return e.Err }

// New creates an *Error.
func New(code Code, msg string) *Error {
	return &Error{Code: code, Message: msg}
}

// Wrap creates an *Error with a wrapped cause.
func Wrap(code Code, msg string, err error) *Error {
	return &Error{Code: code, Message: msg, Err: err}
}

// Is reports whether err is an *Error with the given code.
func Is(err error, code Code) bool {
	if err == nil {
		return false
	}
	if e, ok := err.(*Error); ok {
		return e.Code == code
	}
	return false
}

// HTTPStatus maps an error code to an HTTP status.
func (c Code) HTTPStatus() int {
	switch c {
	case CodeBadRequest, CodeInvalidSource, CodeInvalidIRVersion:
		return 400
	case CodeUnauthorized:
		return 401
	case CodeForbidden:
		return 403
	case CodeNotFound:
		return 404
	case CodeConflict:
		return 409
	case CodeRateLimited:
		return 429
	case CodePayloadTooLarge:
		return 413
	case CodeUnsupported, CodeAIDisabled:
		return 422
	case CodeRepoTooLarge, CodeAcquireFailed:
		return 422
	default:
		return 500
	}
}

// APIError is the JSON error payload.
type APIError struct {
	Error ErrorBody `json:"error"`
}

type ErrorBody struct {
	Code    Code `json:"code"`
	Message string `json:"message"`
	Details any  `json:"details,omitempty"`
}

// MarshalJSON renders the safe public error body (never includes internal cause).
func (e *Error) MarshalJSON() ([]byte, error) {
	body := ErrorBody{Code: e.Code, Message: e.Message}
	if e.Details != nil {
		body.Details = e.Details
	}
	return json.Marshal(APIError{Error: body})
}
