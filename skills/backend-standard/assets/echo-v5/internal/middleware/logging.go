package middleware

import (
	"time"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	"{module}/internal/utils"
)

// RequestLogger binds a request logger (request_id from the RequestID middleware, which must be
// registered before this) into the context for handlers and services, then logs one line per
// request after it completes: event http.request, the route pattern, status, duration_ms, actor_id,
// path_id when the route has an :id, and err for every status >= 400 (the error handler receives
// the error after this line is written). The level follows the status. /health is not logged.
func RequestLogger(logger *zap.Logger) echo.MiddlewareFunc {
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			start := time.Now()
			log := logger.With(zap.String("request_id", c.Response().Header().Get(echo.HeaderXRequestID)))
			c.SetRequest(c.Request().WithContext(utils.WithLogger(c.Request().Context(), log)))

			err := next(c)
			if c.Request().URL.Path == "/health" {
				return err
			}
			status := utils.ResponseStatus(c, err)
			fields := []zap.Field{
				zap.String("event", "http.request"),
				zap.String("method", c.Request().Method),
				zap.String("path", c.Path()), // route pattern, never the resolved URL
				zap.Int("status", status),
				zap.Int64("duration_ms", time.Since(start).Milliseconds()),
				utils.ActorField(c),
			}
			if id := c.Param("id"); id != "" {
				fields = append(fields, zap.String("path_id", id)) // the entity of a 404/409/422 line
			}
			if err != nil {
				fields = append(fields, utils.ErrField(err))
			}
			switch {
			case status >= 500:
				log.Error("request completed", fields...)
			case status >= 400:
				log.Warn("request completed", fields...)
			default:
				log.Info("request completed", fields...)
			}
			return err
		}
	}
}
