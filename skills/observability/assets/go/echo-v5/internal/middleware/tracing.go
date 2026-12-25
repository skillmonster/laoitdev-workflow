package middleware

import (
	"github.com/labstack/echo/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/trace"

	"{module}/internal/utils"
)

// Tracing opens the server span of a request. Register it after RequestID and before RequestLogger,
// which reads trace_id from the context. internal = only our own services can reach this API: it then
// continues the caller's trace. A public API passes false, because traceparent is outside input.
// The span holds the route pattern, never the URL, the query or the client address.
func Tracing(internal bool) echo.MiddlewareFunc {
	tracer := otel.Tracer("http.server")
	return func(next echo.HandlerFunc) echo.HandlerFunc {
		return func(c *echo.Context) error {
			if c.Request().URL.Path == "/health" {
				return next(c)
			}
			ctx := c.Request().Context()
			if internal {
				ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier{"traceparent": c.Request().Header.Get("traceparent")})
			}
			method := c.Request().Method
			ctx, span := tracer.Start(ctx, method, trace.WithSpanKind(trace.SpanKindServer),
				trace.WithAttributes(attribute.String("request_id", c.Response().Header().Get(echo.HeaderXRequestID))))
			defer span.End()
			c.SetRequest(c.Request().WithContext(ctx))

			err := next(c)
			status := utils.ResponseStatus(c, err)
			route := c.Path()
			span.SetName(method + " " + route)
			span.SetAttributes(
				attribute.String("http.request.method", method),
				attribute.String("http.route", route),
				attribute.Int("http.response.status_code", status),
			)
			if status >= 500 {
				span.SetStatus(codes.Error, "")
			}
			return err
		}
	}
}
