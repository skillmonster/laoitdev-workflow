package utils

import (
	"errors"

	"github.com/gofiber/fiber/v3"
)

// Context extraction helpers centralize the type assertion on c.Locals so handlers
// never write raw `c.Locals("user_id").(int)`. Add project-specific getters
// (GetTenantID, GetRole, ...) here following the same shape.
// Fiber v3: these take fiber.Ctx, not *fiber.Ctx.

var errNoUserID = errors.New("user id not found in context")

// GetUserIDAsInt reads the authenticated user id (set by the auth middleware). It logs through the
// request logger, so the warning carries request_id without the handler passing a logger in.
func GetUserIDAsInt(c fiber.Ctx) (int, error) {
	v := c.Locals("user_id")
	id, ok := v.(int)
	if !ok {
		Logger(c.Context()).Warn("user id missing or wrong type in context")
		return 0, errNoUserID
	}
	return id, nil
}

// GetUserIDAsString reads the authenticated user id as a string (e.g. UUID).
func GetUserIDAsString(c fiber.Ctx) (string, error) {
	v := c.Locals("user_id")
	id, ok := v.(string)
	if !ok {
		Logger(c.Context()).Warn("user id missing or wrong type in context")
		return "", errNoUserID
	}
	return id, nil
}
