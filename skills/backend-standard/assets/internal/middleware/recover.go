package middleware

import (
	"fmt"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
	"{module}/internal/utils"
)

// panicError lets a recovered panic value go through utils.ErrField.
type panicError struct{ v any }

func (p panicError) Error() string { return fmt.Sprint(p.v) }

// Recover catches panics, logs them through the request logger (RequestLogger runs outside this),
// and returns a typed 500 for the error handler — never the panic value or a stack trace to the client.
func Recover() fiber.Handler {
	return func(c *fiber.Ctx) (err error) {
		defer func() {
			if r := recover(); r != nil {
				utils.Logger(c.UserContext()).Error("panic recovered",
					zap.String("event", "http.panic"),
					zap.String("method", c.Method()),
					zap.String("path", c.Route().Path), // actor_id is already on the request logger after Auth
					utils.ErrField(panicError{v: r}),
				)
				err = apperr.NewInternalError("internal server error") // the error handler writes the body
			}
		}()
		return c.Next()
	}
}
