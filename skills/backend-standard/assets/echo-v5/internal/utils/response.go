// Package utils holds transport-level helpers shared by every handler: a uniform success envelope,
// the one error handler (errors.go), pagination, validation, request parsing, logging fields and
// context extraction.
package utils

import (
	"net/http"

	"github.com/labstack/echo/v5"
)

// A success body holds the data only. code, message and detail belong to errors (errors.go).

// FlatSuccessObject returns one named entity or a bare list: {"<key>": obj}.
// Use an entity name for key ("user", "users"), never "data".
func FlatSuccessObject(c *echo.Context, key string, obj any) error {
	return c.JSON(http.StatusOK, map[string]any{key: obj})
}

// FlatSuccessCreated is FlatSuccessObject with a 201.
func FlatSuccessCreated(c *echo.Context, key string, obj any) error {
	return c.JSON(http.StatusCreated, map[string]any{key: obj})
}

// FlatSuccess returns a named list plus pagination metadata.
func FlatSuccess(c *echo.Context, key string, arr any, meta PageMeta) error {
	return c.JSON(http.StatusOK, map[string]any{key: arr, "pagination": meta})
}

// FlatSuccessNoContent answers a delete or a logout: 204, no body.
func FlatSuccessNoContent(c *echo.Context) error {
	return c.NoContent(http.StatusNoContent)
}

// Errors are not written here. A handler returns a typed error from internal/errors (or
// utils.HandleError(c, err) for a service error) and ErrorHandler writes the one error body.
