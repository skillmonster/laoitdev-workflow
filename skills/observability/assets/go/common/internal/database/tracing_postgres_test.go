package database

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"go.opentelemetry.io/otel"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
)

// The span says which query failed and why, and holds neither an argument nor the error text.
func TestQueryTracerHidesValues(t *testing.T) {
	rec := tracetest.NewSpanRecorder()
	otel.SetTracerProvider(sdktrace.NewTracerProvider(sdktrace.WithSpanProcessor(rec)))
	var tr queryTracer
	ctx := tr.TraceQueryStart(context.Background(), nil, pgx.TraceQueryStartData{SQL: "insert INTO users (email) VALUES ($1)", Args: []any{"mali@example.com"}})
	tr.TraceQueryEnd(ctx, nil, pgx.TraceQueryEndData{Err: &pgconn.PgError{Code: "23505", ConstraintName: "uq_users_email", Message: "duplicate", Detail: "Key (email)=(mali@example.com)"}})
	spans := rec.Ended()
	if len(spans) != 1 || spans[0].Name() != "INSERT" {
		t.Fatalf("spans: %v", spans)
	}
	got := fmt.Sprint(spans[0].Attributes(), spans[0].Events(), spans[0].Status())
	if strings.Contains(got, "mali") || !strings.Contains(got, "23505") || !strings.Contains(got, "uq_users_email") {
		t.Fatalf("attributes: %s", got)
	}
}
