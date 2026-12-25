package utils

import (
	"errors"

	"github.com/labstack/echo/v5"
)

// Context extraction helpers centralize the type assertion on c.Get so handlers
// never write raw `c.Get("user_id").(int)`. Add project-specific getters
// (GetTenantID, GetRole, ...) here following the same shape.
// Echo: c.Get reads a context value, never a header.

var errNoUserID = errors.New("user id not found in context")

// GetUserIDAsInt reads the authenticated user id (set by the auth middleware). It logs through the
// request logger, so the warning carries request_id without the handler passing a logger in.
func GetUserIDAsInt(c *echo.Context) (int, error) {
	v := c.Get("user_id")
	id, ok := v.(int)
	if !ok {
		Logger(c.Request().Context()).Warn("user id missing or wrong type in context")
		return 0, errNoUserID
	}
	return id, nil
}

// GetUserIDAsString reads the authenticated user id as a string (e.g. UUID).
func GetUserIDAsString(c *echo.Context) (string, error) {
	v := c.Get("user_id")
	id, ok := v.(string)
	if !ok {
		Logger(c.Request().Context()).Warn("user id missing or wrong type in context")
		return "", errNoUserID
	}
	return id, nil
}
