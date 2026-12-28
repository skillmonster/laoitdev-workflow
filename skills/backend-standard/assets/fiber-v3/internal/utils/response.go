// Package utils holds transport-level helpers shared by every handler: a uniform success envelope,
// the one error handler (errors.go), pagination, validation, request parsing, logging fields and
// context extraction.
// Fiber v3: every helper takes fiber.Ctx, not *fiber.Ctx.
package utils

import "github.com/gofiber/fiber/v3"

// A success body holds the data only. code, message and detail belong to errors (errors.go).

// FlatSuccessObject returns one named entity or a bare list: {"<key>": obj}.
// Use an entity name for key ("user", "users"), never "data".
func FlatSuccessObject(c fiber.Ctx, key string, obj any) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{key: obj})
}

// FlatSuccessCreated is FlatSuccessObject with a 201.
func FlatSuccessCreated(c fiber.Ctx, key string, obj any) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{key: obj})
}

// FlatSuccess returns a named list plus pagination metadata.
func FlatSuccess(c fiber.Ctx, key string, arr any, meta PageMeta) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{key: arr, "pagination": meta})
}

// FlatSuccessNoContent answers a delete or a logout: 204, no body.
func FlatSuccessNoContent(c fiber.Ctx) error {
	return c.SendStatus(fiber.StatusNoContent)
}

// Errors are not written here. A handler returns a typed error from internal/errors (or
// utils.HandleError(c, err) for a service error) and ErrorHandler writes the one error body.
