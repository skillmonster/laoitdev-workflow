// Package middleware holds HTTP middleware.
//
// auth.go is a STUB. It demonstrates the contract the rest of the app relies on —
// putting an authenticated user id onto the request context so utils.GetUserIDAsInt
// can read it — but it does NOT verify anything. Replace verifyToken with real
// JWT/session verification before using this anywhere real.
// Fiber v3: the handler takes fiber.Ctx, not *fiber.Ctx.
package middleware

import (
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// Auth is a placeholder auth middleware. Swap the body for real verification; keep the contract:
// on success, set "user_id" on c.Locals and add actor_id to the request logger. A rejection returns
// a typed 401 to the error handler; the request line records it (warn, err object), so Auth does
// not log it again.
func Auth() fiber.Handler {
	return func(c fiber.Ctx) error {
		token := strings.TrimPrefix(c.Get("Authorization"), "Bearer ")
		if token == "" {
			return apperr.Unauthorized("authentication required")
		}

		// TODO: replace with real verification. This stub trusts any non-empty token.
		userID, err := verifyToken(token)
		if err != nil {
			return apperr.Unauthorized("invalid token")
		}

		// The stable contract: downstream reads the user id via utils.GetUserIDAsInt.
		c.Locals("user_id", userID)
		// Every line a service writes for this request now carries actor_id (the logging contract).
		ctx := c.Context()
		c.SetContext(utils.WithLogger(ctx, utils.Logger(ctx).With(zap.String("actor_id", strconv.Itoa(userID)))))
		return c.Next()
	}
}

// verifyToken is a STUB. Replace with real token verification returning the user id.
func verifyToken(token string) (int, error) {
	// Placeholder: pretend every non-empty token maps to user 1.
	_ = token
	return 1, nil
}
