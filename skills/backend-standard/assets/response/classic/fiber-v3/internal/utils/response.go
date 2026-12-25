// Package utils holds transport-level helpers shared by every handler: a uniform success envelope,
// the one error handler (errors.go), pagination, validation, request parsing, logging fields and
// context extraction.
// Fiber v3: every helper takes fiber.Ctx, not *fiber.Ctx.
package utils

import "github.com/gofiber/fiber/v3"

// FlatSuccessObject returns a single named entity: {"message":..., "<key>": obj}.
// Use an entity name for key ("user"), never "data".
func FlatSuccessObject(c fiber.Ctx, message, key string, obj interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": message,
		key:       obj,
	})
}

// FlatSuccessCreated is FlatSuccessObject with a 201.
func FlatSuccessCreated(c fiber.Ctx, message, key string, obj interface{}) error {
	return c.Status(fiber.StatusCreated).JSON(fiber.Map{
		"message": message,
		key:       obj,
	})
}

// FlatSuccessMessage answers without an entity (a delete, a logout): {"message":...}.
func FlatSuccessMessage(c fiber.Ctx, message string) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{"message": message})
}

// FlatSuccessArray returns a bare named array: {"message":..., "<key>": [...]}.
func FlatSuccessArray(c fiber.Ctx, message, key string, arr interface{}) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message": message,
		key:       arr,
	})
}

// FlatSuccess returns a named array plus pagination metadata.
func FlatSuccess(c fiber.Ctx, message, key string, arr interface{}, meta PageMeta) error {
	return c.Status(fiber.StatusOK).JSON(fiber.Map{
		"message":    message,
		key:          arr,
		"pagination": meta,
	})
}

// Errors are not written here. A handler returns a typed error from internal/errors (or
// utils.HandleError(c, err) for a service error) and ErrorHandler writes the one error body.
