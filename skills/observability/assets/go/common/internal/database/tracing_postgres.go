// Postgres projects copy this file as internal/database/tracing.go instead of the MySQL one.
package database

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/jackc/pgx/v5"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/trace"
)

// queryTracer is set as ConnConfig.Tracer in Connect when AGENTS.md lists `traces`: one span per Query,
// QueryRow and Exec with the placeholder SQL. The arguments are never read. A failed query gets the
// SQLSTATE and constraint, never the error text, which can quote row values; so the DB span is not
// marked as an error, the request span is. Batch and CopyFrom make no span.
type queryTracer struct{}

func (queryTracer) TraceQueryStart(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryStartData) context.Context {
	verb, _, _ := strings.Cut(strings.TrimSpace(data.SQL), " ")
	ctx, _ = otel.Tracer("db").Start(ctx, strings.ToUpper(verb), trace.WithSpanKind(trace.SpanKindClient), trace.WithAttributes(
		attribute.String("db.system.name", "postgresql"),
		attribute.String("db.query.text", data.SQL),
	))
	return ctx
}

func (queryTracer) TraceQueryEnd(ctx context.Context, _ *pgx.Conn, data pgx.TraceQueryEndData) {
	span := trace.SpanFromContext(ctx)
	defer span.End()
	if data.Err == nil || errors.Is(data.Err, pgx.ErrNoRows) {
		return
	}
	code, constraint, _, ok := ErrInfo(data.Err)
	if !ok {
		span.SetAttributes(attribute.String("error.type", fmt.Sprintf("%T", data.Err)))
		return
	}
	span.SetAttributes(attribute.String("error.type", code))
	if constraint != "" {
		span.SetAttributes(attribute.String("db.constraint", constraint))
	}
}
