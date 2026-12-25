// Package errors is the coded response standard (AGENTS.md "Response: coded"). It holds the project's
// typed errors (backend-error-validation) and, in codes.go, the registry of every answer. A service
// logs the raw error itself and returns one of these; never %w-wrap a repository error into one.
// No web framework import: the same file serves every framework.
package errors

import (
	"fmt"
	"net/http"
	"strconv"
	"strings"
)

// FieldError is one offending field of a 422.
type FieldError struct {
	Field   string `json:"field"`
	Tag     string `json:"tag"`
	Message string `json:"message"`
}

// Error is the one typed error.
type Error struct {
	code   Code
	detail string
	Fields []FieldError // validation only
}

// Error is the text of a log line. The client gets Name and Detail.
func (e *Error) Error() string  { return e.code.name + ": " + e.detail }
func (e *Error) Code() string   { return e.code.number }
func (e *Error) Name() string   { return e.code.name }
func (e *Error) Detail() string { return e.detail }
func (e *Error) Status() int    { return e.code.Status() }

// New is a standard or business error with the sentence of its code.
func New(c Code) *Error {
	if c == (Code{}) { // the zero value: a programming error, not an answer
		c = InternalError
	}
	return &Error{code: c, detail: c.detail}
}

// WithDetail replaces the sentence when it needs values. Safe text only, never err.Error(). A 5xx
// keeps its own sentence.
func (e *Error) WithDetail(format string, args ...any) *Error {
	if e.Status() < 500 {
		e.detail = fmt.Sprintf(format, args...)
	}
	return e
}

// NewValidationError is the common 422 listing the offending fields; utils.ValidateAs gives it the
// code of a module.
func NewValidationError(fields ...FieldError) *Error {
	return New(ValidationFailed).withFields(fields)
}

// WithCode is the same 422 under the code of a module.
func (e *Error) WithCode(c Code) *Error { return New(c).withFields(e.Fields) }

func (e *Error) withFields(fields []FieldError) *Error {
	e.Fields = fields
	return e
}

// Internal and Unauthenticated are the two answers the shared starter files give. Both response
// standards define them, so those files hold no code and no sentence.
func Internal() *Error        { return New(InternalError) }
func Unauthenticated() *Error { return New(Unauthorized) }

// OfStatus is the common code of an error the web framework raises (404, 405, 413, ...).
func OfStatus(status int) *Error {
	number, text := strconv.Itoa(status)+"0000", http.StatusText(status)
	if status < 400 || text == "" {
		return Internal()
	}
	if c, ok := registry[number]; ok {
		return New(c)
	}
	return New(Code{number, strings.ToUpper(strings.NewReplacer(" ", "_", "-", "_", "'", "").Replace(text)), text + "."})
}
