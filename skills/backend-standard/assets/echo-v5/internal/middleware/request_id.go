package middleware

import (
	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

// RequestID adopts an inbound X-Request-Id only when it is a UUID and mints one otherwise: the
// header comes from outside, and Echo's own middleware accepts any text. It echoes the id back.
func RequestID() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			id := c.Request().Header.Get(echo.HeaderXRequestID)
			// 36 first: Validate also accepts the urn: and braced forms
			if len(id) != 36 || uuid.Validate(id) != nil {
				id = uuid.NewString()
				c.Request().Header.Set(echo.HeaderXRequestID, id)
			}
			c.Response().Header().Set(echo.HeaderXRequestID, id)
			return next(c)
		}
	}
}
