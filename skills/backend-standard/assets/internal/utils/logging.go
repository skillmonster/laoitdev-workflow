package utils

import (
	"context"
	"errors"
	"fmt"
	"strconv"

	"github.com/gofiber/fiber/v2"
	"go.uber.org/zap"

	"{module}/internal/database"
	apperr "{module}/internal/errors"
)

// The structured-logging contract in zap: the request logger, the err object, ids as strings.

type loggerKey struct{}

// WithLogger stores the request logger in ctx. The request middleware calls it once per request
// and Auth once more to add actor_id; nothing else should.
func WithLogger(ctx context.Context, l *zap.Logger) context.Context {
	return context.WithValue(ctx, loggerKey{}, l)
}

// Logger returns the request logger (request_id and, after auth, actor_id already on it). Outside
// a request it returns a no-op logger, so services and tests need no nil check.
func Logger(ctx context.Context) *zap.Logger {
	if l, ok := ctx.Value(loggerKey{}).(*zap.Logger); ok {
		return l
	}
	return zap.NewNop()
}

// ErrField is the contract's err object {type, message, code, status, constraint}. Use it instead of
// zap.Error, whose key is "error" and whose value is a bare string. The text stays in the server
// log; the client only ever gets the typed error's safe message. A database error is described by
// database.ErrInfo, because its own text can quote row values (an email in a duplicate key).
func ErrField(err error) zap.Field {
	if code, constraint, text, ok := database.ErrInfo(err); ok {
		fields := []zap.Field{zap.String("type", "database"), zap.String("message", text), zap.String("code", code)}
		if constraint != "" {
			fields = append(fields, zap.String("constraint", constraint))
		}
		return zap.Dict("err", fields...)
	}
	fields := []zap.Field{zap.String("type", fmt.Sprintf("%T", err)), zap.String("message", err.Error())}
	var ae *apperr.Error
	var fe *fiber.Error
	switch {
	case errors.As(err, &ae):
		fields = append(fields, zap.Int("status", ae.Status()), zap.String("code", ae.Code()))
	case errors.As(err, &fe):
		fields = append(fields, zap.Int("status", fe.Code))
		if fe.Code == fiber.StatusNotFound { // v2 puts the requested URL in this text
			fields[1] = zap.String("message", "no such route")
		}
	}
	return zap.Dict("err", fields...)
}

// StatusOf is the HTTP status an error maps to: a typed error or a *fiber.Error carries its own;
// anything else is a 500. ErrorHandler and the request logger both use it.
func StatusOf(err error) int {
	var ae *apperr.Error
	var fe *fiber.Error
	switch {
	case errors.As(err, &ae):
		return ae.Status()
	case errors.As(err, &fe):
		return fe.Code
	}
	return fiber.StatusInternalServerError
}

// ActorField is actor_id from the auth middleware (c.Locals("user_id")), as a string. Before auth
// it is zap.Skip(), so it is safe on every line.
func ActorField(c *fiber.Ctx) zap.Field {
	switch v := c.Locals("user_id").(type) {
	case int:
		return zap.String("actor_id", strconv.Itoa(v))
	case string:
		return zap.String("actor_id", v)
	}
	return zap.Skip()
}

// IDField is an entity id as the contract wants it: a string.
func IDField(name string, id int) zap.Field { return zap.String(name, strconv.Itoa(id)) }
