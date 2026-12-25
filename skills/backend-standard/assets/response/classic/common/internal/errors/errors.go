// Package errors is the classic response standard (AGENTS.md "Response: classic"). It holds the
// project's typed errors (backend-error-validation). Each carries a
// plain-language message that is safe to show a client and the HTTP status it maps to. A service
// logs the raw error itself and returns one of these; never %w-wrap a repository error into one.
// No web framework import: the same file serves every framework.
package errors

import "fmt"

// Codes of the error body.
const (
	CodeBadRequest       = "BAD_REQUEST"
	CodeUnauthorized     = "UNAUTHORIZED"
	CodeForbidden        = "FORBIDDEN"
	CodeNotFound         = "NOT_FOUND"
	CodeConflict         = "CONFLICT"
	CodeValidationFailed = "VALIDATION_FAILED"
	CodeInternal         = "INTERNAL_ERROR"
	CodeTooManyRequests  = "TOO_MANY_REQUESTS"
)

// FieldError is one offending field of a 422.
type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// Error is the one typed error; the constructors below set status and code.
type Error struct {
	status  int
	code    string
	message string
	Fields  []FieldError // validation only
}

func (e *Error) Error() string { return e.message }
func (e *Error) Code() string  { return e.code }
func (e *Error) Status() int   { return e.status }

// NewValidationError is a 422 listing the offending fields.
func NewValidationError(fields ...FieldError) *Error {
	return &Error{status: 422, code: CodeValidationFailed, message: "validation failed", Fields: fields}
}

// EntityNotFound is a 404: "user 12 not found".
func EntityNotFound(entity string, id any) *Error {
	return &Error{status: 404, code: CodeNotFound, message: fmt.Sprintf("%s %v not found", entity, id)}
}

// EntityExists is a 409: "user with this email already exists".
func EntityExists(entity, field string) *Error {
	return &Error{status: 409, code: CodeConflict, message: fmt.Sprintf("%s with this %s already exists", entity, field)}
}

// NewBusinessError is a 400: a malformed request or a rule that says no.
func NewBusinessError(message string) *Error {
	return &Error{status: 400, code: CodeBadRequest, message: message}
}

// Unauthorized is a 401.
func Unauthorized(message string) *Error {
	return &Error{status: 401, code: CodeUnauthorized, message: message}
}

// Forbidden is a 403.
func Forbidden(message string) *Error {
	return &Error{status: 403, code: CodeForbidden, message: message}
}

// NewInternalError is a 500 with safe text (no SQL, no schema).
func NewInternalError(message string) *Error {
	return &Error{status: 500, code: CodeInternal, message: message}
}

// Internal and Unauthenticated are the two answers the shared starter files give. Both response
// standards define them, so those files hold no code and no sentence.
func Internal() *Error        { return NewInternalError("internal server error") }
func Unauthenticated() *Error { return Unauthorized("authentication required") }

// TooManyRequests is a 429 (a rate limit reached, e.g. the login limiter of backend-auth).
func TooManyRequests(message string) *Error {
	return &Error{status: 429, code: CodeTooManyRequests, message: message}
}
