# Go / Fiber

zap, configured to emit the contract field names. zap is what `backend-standard` and its starter
(`assets/`) use; the files below are the starter's `cmd/api/main.go`, `internal/utils/logging.go`
and `internal/middleware/logging.go`, so a new project copies them instead of writing this. slog or
zerolog are fine alternatives when a project already has one: mirror the same field names.

## Contents

- [The logger](#the-logger)
- [Fiber middleware](#fiber-middleware)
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

## Fiber middleware

Three things, in this order, outermost first: adopt or generate the request id, log one line per
request on the way out (and bind a request logger into the context), recover panics.

```go
app.Use(middleware.RequestID())            // reuses an incoming X-Request-Id that is a UUID, else mints one; echoes it back
app.Use(middleware.RequestLogger(logger))
app.Use(middleware.Recover())
```

The sample is Fiber **v2** (`*fiber.Ctx`, `c.UserContext`, `c.SetUserContext`,
`c.Locals("requestid")`). `backend-standard` selects `references/v2.md` or `references/v3.md` from
`go.mod`; read that one first. On v3 the handler takes `fiber.Ctx`, the imports are
`github.com/gofiber/fiber/v3` and `.../v3/middleware/requestid`, the context lines are
`c.SetContext(utils.WithLogger(c.Context(), log))`, and the id is `requestid.FromContext(c)`.
`middleware.RequestID` (starter, `request_id.go`) wraps Fiber's `requestid` on both majors, because Fiber
accepts any inbound text.
`c.Route().Path`, `c.Response().StatusCode()` and `c.Method()` are the same on both.

```go
func RequestLogger(logger *zap.Logger) fiber.Handler {
	return func(c *fiber.Ctx) error {
		start := time.Now()
		rid, _ := c.Locals("requestid").(string)
		log := logger.With(zap.String("request_id", rid))
		c.SetUserContext(utils.WithLogger(c.UserContext(), log)) // handlers and services read it back

		err := c.Next()
		if c.Path() == "/health" {
			return err
		}
		status := c.Response().StatusCode()
		if err != nil { // the error handler has not run yet; a typed error maps itself (see Errors)
			status = utils.StatusOf(err)
		}
		fields := []zap.Field{
			zap.String("event", "http.request"),
			zap.String("method", c.Method()),
			zap.String("path", c.Route().Path), // route pattern, never the resolved URL
			zap.Int("status", status),
			zap.Int64("duration_ms", time.Since(start).Milliseconds()),
			utils.ActorField(c),
		}
		if id := c.Params("id"); id != "" {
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
```

Two details that matter: `c.Route().Path` gives `/api/v1/merchants/:id`; `c.Path()` gives
`/api/v1/merchants/MCH-000482`, unbounded cardinality, ungroupable. And the request logger is
bound once here: a service never adds `request_id` by hand.

`Recover` logs the panic through the request logger with `utils.ErrField(panicError{r})` and
`event: http.panic`, then writes a generic 500; the panic value never reaches the client.

---

## Using it in handlers and services

Pull the logger from the context so service code does not depend on Fiber. `utils.Logger(ctx)`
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

A handler passes `c.UserContext()` (v3: `c.Context()`) into the service; `Auth` has already added
`actor_id` to the request logger in that context, so no line adds it by hand (the key would appear
twice). Ids are strings: `utils.IDField("item_id", id)` converts an int id.

---

## Errors

`zap.Error(err)` renders `"error": "message string"`: the wrong key and a plain string. Use
`utils.ErrField(err)`, which renders the contract's object:

```go
func ErrField(err error) zap.Field {
	if code, constraint, text, ok := database.ErrInfo(err); ok { // a driver error: its own text can quote row values
		fields := []zap.Field{zap.String("type", "database"), zap.String("message", text), zap.String("code", code)}
		if constraint != "" {
			fields = append(fields, zap.String("constraint", constraint))
		}
		return zap.Dict("err", fields...)
	}
	fields := []zap.Field{zap.String("type", fmt.Sprintf("%T", err)), zap.String("message", err.Error())}
	var fe *fiber.Error
	if errors.As(err, &fe) {
		fields = append(fields, zap.Int("status", fe.Code))
		if fe.Code == fiber.StatusNotFound { // v2 puts the requested URL in this text
			fields[1] = zap.String("message", "no such route")
		}
	}
	var coded interface{ Code() string } // the project's typed error (backend-error-validation)
	if errors.As(err, &coded) {
		fields = append(fields, zap.String("code", coded.Code()))
	}
	return zap.Dict("err", fields...)
}
```

`StatusOf(err)` is the same lookup for the status alone (a `*fiber.Error` or the project's typed
error; anything else is 500). When the project adds its typed error, extend both in one place.

**No stack traces.** `DisableStacktrace` stays true; `step`, `event` and the entity ids locate a
failure faster than 30 frames of runtime internals. **Never double-log**: the repository returns
errors, the service logs unexpected failures once with context (see `backend-logging`), the handler
returns the typed error (`utils.HandleError(c, err)` returns it unchanged) so the chain reaches
`ErrorHandler`, the one body writer, and the request line is the one record of the response: for
every status ≥ 400 it carries `err`, `actor_id` and `path_id`. An expected outcome (404, 409, 422)
is logged by nobody else.

---

## Outbound calls and MySQL

Forward the id on every outgoing HTTP call: read it once from `c.Locals("requestid")` (v3:
`requestid.FromContext(c)`), put it in the context next to the logger, and set `X-Request-Id` in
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
- Never log `c.Request().Header` wholesale: it carries cookies and `Authorization`.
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
