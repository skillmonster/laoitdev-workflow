// Package utils holds transport-level helpers shared by every handler: a uniform success envelope,
// the one error handler (errors.go), pagination, validation, request parsing, logging fields and
// context extraction.
package utils

import (
	"github.com/labstack/echo/v5"

	apperr "{module}/internal/errors"
)

// The HTTP status of an answer comes from its code: SaleCreated ("2010300") is a 201.

// FlatSuccessObject returns one named entity or a bare list: {"code", "message", "detail", "<key>": obj}.
// Use an entity name for key ("user", "users"), never "data".
func FlatSuccessObject(c *echo.Context, code apperr.Code, key string, obj any) error {
	return c.JSON(code.Status(), map[string]any{
		"code": code.Number(), "message": code.Name(), "detail": code.Detail(),
		key: obj,
	})
}

// FlatSuccess returns a named list plus pagination metadata.
func FlatSuccess(c *echo.Context, code apperr.Code, key string, arr any, meta PageMeta) error {
	return c.JSON(code.Status(), map[string]any{
		"code": code.Number(), "message": code.Name(), "detail": code.Detail(),
		key:          arr,
		"pagination": meta,
	})
}

// FlatSuccessMessage answers without an entity (a delete, a logout).
func FlatSuccessMessage(c *echo.Context, code apperr.Code) error {
	return c.JSON(code.Status(), map[string]any{
		"code": code.Number(), "message": code.Name(), "detail": code.Detail(),
	})
}

// Errors are not written here. A handler returns a typed error from internal/errors (or
// utils.HandleError(c, err) for a service error) and ErrorHandler writes the one error body.
