# Go (Fiber or Echo)

zap, configured to emit the contract field names. zap is what `backend-standard` and its starter
(`assets/`) use; the code is in the starter's `cmd/api/main.go`, `internal/utils/logging.go`
and `internal/middleware/logging.go`, so a new project copies them instead of writing this. slog or
zerolog are fine alternatives when a project already has one: mirror the same field names.

## Contents

- [The logger](#the-logger)
- [Request middleware](#request-middleware)
- [Using it in handlers and services](#using-it-in-handlers-and-services)
- [Errors](#errors)
- [Outbound calls and MySQL](#outbound-calls-and-mysql)
- [Redaction](#redaction)
- [Gotchas](#gotchas)

---

## The logger

Built once in `main`, injected everywhere (never a package global). zap's production defaults are
`ts` (float seconds), `msg`, a caller field and a stack trace on `error`: every one of them breaks
the contract, so the config sets the names explicitly.

```go
func newLogger(cfg *config.Config) (*zap.Logger, error) {
	zc := zap.NewProductionConfig()
	if err := zc.Level.UnmarshalText([]byte(cfg.LogLevel)); err != nil { // LOG_LEVEL, default info
		return nil, fmt.Errorf("LOG_LEVEL %q: %w", cfg.LogLevel, err)
	}
	zc.Sampling = nil                               // every failure line, no sampling
	zc.OutputPaths = []string{"stdout"}             // one JSON line per event on stdout
	zc.ErrorOutputPaths = []string{"stdout"}
	zc.DisableCaller = true
	zc.DisableStacktrace = true                     // context fields replace stacks
	zc.EncoderConfig.TimeKey = "time"
	zc.EncoderConfig.MessageKey = "message"         // level stays "level", lowercase
	zc.EncoderConfig.EncodeTime = func(t time.Time, enc zapcore.PrimitiveArrayEncoder) {
		enc.AppendString(t.UTC().Format("2006-01-02T15:04:05.000Z"))
	}
	if cfg.Env == "local" {
		zc.Encoding = "console"                     // readable only on a laptop; dev stays JSON
	}
	return zc.Build(zap.Fields(zap.String("service", cfg.AppName), zap.String("env", cfg.Env)))
}
```

`service` and `env` ride on every line as base fields. `APP_ENV` and `LOG_LEVEL` are read by
`config.Load()`.

---

## Request middleware

Three things, in this order, outermost first: adopt or generate the request id, log one line per
request on the way out (and bind a request logger into the context), recover panics.

```go
app.Use(middleware.RequestID())            // reuses an incoming X-Request-Id that is a UUID, else mints one; echoes it back
app.Use(middleware.RequestLogger(logger))
app.Use(middleware.Recover())
```

The code is in the starter, one copy per framework: `backend-standard/assets/<fiber-v2 | fiber-v3 | echo-v5>/internal/middleware/`
(`request_id.go`, `logging.go`, `recover.go`). `backend-standard` names the framework from `go.mod`; copy from
that folder only. What each copy guarantees:

- One line per request, `event: http.request`, with `method`, `path`, `status`, `duration_ms`, `actor_id` after
  `Auth`, `path_id` when the route has an `:id`, and `err` for every status >= 400. `/health` is not logged.
- `path` is the route pattern, `/api/v1/merchants/:id`. The resolved URL has unbounded cardinality and cannot be
  grouped.
- The error handler runs after this line, so the status of a returned error comes from `utils.StatusOf(err)`.
- The request logger is bound once: a service never adds `request_id` by hand.
- `Recover` logs the panic through the request logger with `utils.ErrField(panicError{r})` and
  `event: http.panic`, then returns a generic 500; the panic value never reaches the client.

---

## Using it in handlers and services

Pull the logger from the context so service code does not depend on the web framework. `utils.Logger(ctx)`
returns a no-op logger when nothing was attached, so tests and background jobs need no nil check.

```go
func (s *SlipService) Verify(ctx context.Context, in VerifyInput) (*Slip, error) {
	log := utils.Logger(ctx) // request_id and actor_id (after Auth) are already on it
	started := time.Now()

	slip, err := s.decode(ctx, in.Image)
	if err != nil {
		log.Error("slip verification failed",
			zap.String("event", "slip.verify"),
			zap.String("step", "emvco_parse"),
			zap.String("merchant_id", in.MerchantID),
			zap.Int64("duration_ms", time.Since(started).Milliseconds()),
			utils.ErrField(err),
		)
		return nil, err
	}

	log.Info("slip verified",
		zap.String("event", "slip.verify"),
		zap.String("merchant_id", in.MerchantID),
		zap.Int64("duration_ms", time.Since(started).Milliseconds()),
	)
	return slip, nil
}
```

A handler passes the request context into the service (`c.Context()` on Fiber v3, `c.UserContext()` on v2,
`c.Request().Context()` on Echo); `Auth` has already added
`actor_id` to the request logger in that context, so no line adds it by hand (the key would appear
twice). Ids are strings: `utils.IDField("item_id", id)` converts an int id.

---

## Errors

`zap.Error(err)` renders `"error": "message string"`: the wrong key and a plain string. Use
`utils.ErrField(err)`, which renders the contract's object:

- A driver error becomes `type: database` with the driver code and the constraint name, because its own text can
  quote row values.
- A typed error adds `status` and `code`; an error of the web framework adds `status`.

`StatusOf(err)` is the same lookup for the status alone; anything it does not know is 500. Both are in
`internal/utils/logging.go` of the starter. When the project adds another typed error, extend both in one place.

**No stack traces.** `DisableStacktrace` stays true; `step`, `event` and the entity ids locate a
failure faster than 30 frames of runtime internals. **Never double-log**: the repository returns
errors, the service logs unexpected failures once with context (see `backend-logging`), the handler
returns the typed error (`utils.HandleError(c, err)` returns it unchanged) so the chain reaches
`ErrorHandler`, the one body writer, and the request line is the one record of the response: for
every status ≥ 400 it carries `err`, `actor_id` and `path_id`. An expected outcome (404, 409, 422)
is logged by nobody else.

---

## Outbound calls and MySQL

Forward the id on every outgoing HTTP call: read it once where `RequestLogger` does, put it in the context next to the logger, and set `X-Request-Id` in
the shared HTTP client wrapper, never at call sites.

For MySQL, log **slow queries only** (>100ms), never every query:

```go
utils.Logger(ctx).Warn("slow query",
	zap.String("event", "db.slow_query"),
	zap.String("query", "merchants.list_by_org"), // a NAME, not the SQL text
	zap.Int("rows", n),
	zap.Int64("duration_ms", ms),
)
```

Log a stable query *name*, not the SQL string: the SQL is long, may contain literal values that
are PII, and varies per call.

---

## Redaction

zap has no declarative redact list. Compensate structurally:

- Never log a whole struct with `zap.Any` or `zap.Reflect`. Name fields explicitly.
- Give sensitive types a `MarshalLogObject` that emits redacted values, so `zap.Object` cannot
  print them raw.
- Never log the request headers wholesale: it carries cookies and `Authorization`.
- Never log a request body on auth or credential endpoints; log `body_size_bytes`.
- Add a CI grep for `zap.Any(` on request and user types.

---

## Gotchas

**`zap.Error` is not the contract.** Its key is `error` and its value a string. `utils.ErrField`
everywhere, including `logger.Fatal` in `main`.

**`zap.Duration` is not `duration_ms`.** It emits a float in seconds. Use
`zap.Int64("duration_ms", d.Milliseconds())`.

**Ids are strings.** `zap.Int("user_id", id)` breaks the contract; `utils.IDField` or
`zap.String` with `strconv.Itoa`.

**`fmt.Println` and the default `log` package** write unstructured lines to stdout that pollute
the JSON stream. Grep the diff for both; `log.Fatalf` is allowed only before the logger exists.

**Lao text needs no special handling.** Go strings are UTF-8 and zap emits them unescaped. Confirm
the collector is not re-escaping downstream.
