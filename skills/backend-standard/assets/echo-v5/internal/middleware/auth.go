// Package middleware holds HTTP middleware.
//
// auth.go is a STUB. It demonstrates the contract the rest of the app relies on —
// putting an authenticated user id onto the request context so utils.GetUserIDAsInt
// can read it — but it does NOT verify anything. Replace verifyToken with real
// JWT/session verification before using this anywhere real.
// Echo: c.Get and c.Set are context values here; a header is c.Request().Header.
package middleware

import (
	"strconv"
	"strings"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// Auth is a placeholder auth middleware. Swap the body for real verification; keep the contract:
// on success, set "user_id" on the context (c.Set) and add actor_id to the request logger. A rejection returns
// a typed 401 to the error handler; the request line records it (warn, err object), so Auth does
// not log it again.
func Auth() echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			token := strings.TrimPrefix(c.Request().Header.Get("Authorization"), "Bearer ")
			if token == "" {
				return apperr.Unauthorized("authentication required")
			}

			// TODO: replace with real verification. This stub trusts any non-empty token.
			userID, err := verifyToken(token)
			if err != nil {
				return apperr.Unauthorized("invalid token")
			}

			// The stable contract: downstream reads the user id via utils.GetUserIDAsInt.
			c.Set("user_id", userID)
			// Every line a service writes for this request now carries actor_id (the logging contract).
			ctx := c.Request().Context()
			c.SetRequest(c.Request().WithContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(userID))))))
			return next(c)
		}
	}
}

// verifyToken is a STUB. Replace with real token verification returning the user id.
func verifyToken(token string) (int, error) {
	// Placeholder: pretend every non-empty token maps to user 1.
	_ = token
	return 1, nil
}
