# Traces: OpenTelemetry to Tempo

## Files

Copy and replace `{module}`; `<framework>` is `fiber-v2`, `fiber-v3` or `echo-v5`, the name `backend-standard` reads from `go.mod`:

| From `assets/go/` | To | Provides |
|---|---|---|
| `common/internal/observability/tracing.go` | `internal/observability/tracing.go` | `StartTracing`, `TraceField`, `Transport` |
| `common/internal/database/tracing.go` | `internal/database/tracing.go` | `openTraced` (MySQL, or an existing Postgres project on `database/sql`) |
| `common/internal/database/tracing_postgres.go` | `internal/database/tracing.go` | `queryTracer` (pgx) |
| `<framework>/internal/middleware/tracing.go` | `internal/middleware/tracing.go` | `Tracing(internal bool)` |

`go get go.opentelemetry.io/otel/sdk go.opentelemetry.io/otel/exporters/otlp/otlptrace/otlptracehttp`

The middleware is ours on purpose: the stock Fiber one records the query string and client address (Echo's was not checked).

## Wiring

`main.go`, after the logger and before the database:

```go
stopTracing, err := observability.StartTracing(context.Background(), cfg.AppName, cfg.Env, logger)
if err != nil {
	logger.Fatal("tracing init failed", zap.String("event", "trace.init"), utils.ErrField(err))
}
defer func() {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	_ = stopTracing(ctx) // flush the last spans
}()
```

Middleware order: `RequestID`, `Tracing`, `RequestLogger`, `Metrics`, `Recover`.

```go
app.Use(middleware.RequestID())
app.Use(middleware.Tracing(false)) // true only for an API that nothing but our own services can reach
app.Use(middleware.RequestLogger(logger))
```

`middleware/logging.go`: add one more field, `observability.TraceField(ctx)`, to the `logger.With(...)` that builds the request
logger. `ctx` is the request context that the next line of that file already reads.

`database/db.go`: `sql.Open(` becomes `openTraced(` (add `go get github.com/XSAM/otelsql`). On pgx, before `pgxpool.NewWithConfig`: `pc.ConnConfig.Tracer = queryTracer{}`.

An HTTP client: `&http.Client{Timeout: 10 * time.Second, Transport: observability.Transport{Internal: true}}`. Leave
`Internal` out for a third party.

A step in a service, only when the work is real and not already a DB or HTTP span:

```go
ctx, span := otel.Tracer("service").Start(ctx, "order.price")
defer span.End()
```

Never call `span.RecordError(err)`: it stores the error text. Set `error.type` or leave it to the log line.

## Running it

- Service: join the Docker network `observability`; set `OTEL_EXPORTER_OTLP_ENDPOINT=http://alloy:4318`. Run locally
  without the stack and the only effect is a `trace export failed` warning per batch.
- Stack: add `traces` to `COMPOSE_PROFILES`.
- A request appears in Tempo about 15 s after it ends, because Alloy waits 10 s before deciding what to keep.

## What is kept

All traces with an error (status 500 and above), all slower than 1 s, 10% of the rest. So an ordinary request can have a
`trace_id` in its log line and no trace in Tempo; that is expected. While traffic is low, set `sampling_percentage` to 100
in `alloy/config.alloy`. Alloy holds every open trace in memory for those 10 s; raise its memory before `num_traces`.

Several Alloy instances need load balancing by trace id in front of them; one instance needs nothing.
