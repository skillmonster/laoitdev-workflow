package middleware

import (
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/requestid"
	fiberutils "github.com/gofiber/fiber/v2/utils"
	"github.com/google/uuid"
)

// RequestID adopts an inbound X-Request-Id only when it is a UUID and mints one otherwise: the
// header comes from outside, and Fiber's own middleware accepts any text. It echoes the id back.
func RequestID() fiber.Handler {
	next := requestid.New(requestid.Config{Generator: fiberutils.UUIDv4})
	return func(c *fiber.Ctx) error {
		// 36 first: Validate also accepts the urn: and braced forms
		if id := c.Get(fiber.HeaderXRequestID); len(id) != 36 || uuid.Validate(id) != nil {
			c.Request().Header.Del(fiber.HeaderXRequestID)
		}
		return next(c)
	}
}
