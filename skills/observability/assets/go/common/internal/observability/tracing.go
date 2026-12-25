// Package observability wires tracing (OpenTelemetry). Present only when AGENTS.md lists `traces`.
// It holds no web framework import: the same file serves every framework.
package observability

import (
	"context"
	"fmt"
	"net/http"

	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp"
	"go.opentelemetry.io/otel/propagation"
	"go.opentelemetry.io/otel/sdk/resource"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/trace"
	"go.uber.org/zap"
)

// StartTracing sends every span to OTEL_EXPORTER_OTLP_ENDPOINT in the background; Alloy decides what
// to keep. An unreachable collector drops spans and never fails a request. Call shutdown on exit to
// flush the last spans.
func StartTracing(ctx context.Context, service, env string, logger *zap.Logger) (shutdown func(context.Context) error, err error) {
	exp, err := otlptracehttp.New(ctx)
	if err != nil {
		return nil, fmt.Errorf("otlp exporter: %w", err)
	}
	tp := sdktrace.NewTracerProvider(sdktrace.WithBatcher(exp), sdktrace.WithResource(resource.NewSchemaless(
		attribute.String("service.name", service),
		attribute.String("deployment.environment.name", env),
	)))
	otel.SetTracerProvider(tp)
	otel.SetTextMapPropagator(propagation.TraceContext{})
	// The default handler prints unstructured text to stderr.
	otel.SetErrorHandler(otel.ErrorHandlerFunc(func(err error) {
		logger.Warn("trace export failed", zap.String("event", "trace.export"), zap.NamedError("reason", err))
	}))
	return tp.Shutdown, nil
}

// TraceField is trace_id for the request logger; outside a trace it is zap.Skip().
func TraceField(ctx context.Context) zap.Field {
	if sc := trace.SpanContextFromContext(ctx); sc.IsValid() {
		return zap.String("trace_id", sc.TraceID().String())
	}
	return zap.Skip()
}

// Transport adds a client span to an http.Client. The span holds method, host and status, not the
// URL: a path or query can carry a token. Set Internal only for a client that calls our own services;
// it sends traceparent, which a third party must not receive.
type Transport struct {
	Base     http.RoundTripper // nil = http.DefaultTransport
	Internal bool
}

func (t Transport) RoundTrip(req *http.Request) (*http.Response, error) {
	base := t.Base
	if base == nil {
		base = http.DefaultTransport
	}
	ctx, span := otel.Tracer("http.client").Start(req.Context(), req.Method+" "+req.URL.Hostname(),
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attribute.String("http.request.method", req.Method), attribute.String("server.address", req.URL.Hostname())))
	defer span.End()
	req = req.Clone(ctx) // a RoundTripper must not change its input
	if t.Internal {
		otel.GetTextMapPropagator().Inject(ctx, propagation.HeaderCarrier(req.Header))
	}
	res, err := base.RoundTrip(req)
	if err != nil {
		span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", err)))
		span.SetStatus(codes.Error, "")
		return nil, err
	}
	span.SetAttributes(attribute.Int("http.response.status_code", res.StatusCode))
	if res.StatusCode >= 400 {
		span.SetStatus(codes.Error, "")
	}
	return res, nil
}
