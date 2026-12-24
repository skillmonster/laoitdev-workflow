package middleware

import (
	"strings"

	"github.com/gofiber/fiber/v2"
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
func Tracing(internal bool) fiber.Handler {
	tracer := otel.Tracer("http.server")
	return func(c *fiber.Ctx) error {
		if c.Path() == "/health" {
			return c.Next()
		}
		ctx := c.UserContext()
		if internal {
			ctx = otel.GetTextMapPropagator().Extract(ctx, propagation.MapCarrier{"traceparent": strings.Clone(c.Get("traceparent"))})
		}
		// Clone: Fiber reuses header memory after the request, and spans are exported later.
		method := strings.Clone(c.Method())
		ctx, span := tracer.Start(ctx, method, trace.WithSpanKind(trace.SpanKindServer),
			trace.WithAttributes(attribute.String("request_id", strings.Clone(c.GetRespHeader(fiber.HeaderXRequestID)))))
		defer span.End()
		c.SetUserContext(ctx)

		err := c.Next()
		status := c.Response().StatusCode()
		if err != nil {
			status = utils.StatusOf(err)
		}
		route := c.Route().Path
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
