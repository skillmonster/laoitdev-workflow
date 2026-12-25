# Echo v5 notes for the backend skills

Research notes, not a skill. Source for writing `backend-standard/references/echo.md` and `assets/echo/`.
Read: every page of echo.labstack.com (guide 15, middleware 25, cookbook 17; docs say "Release docs · Echo v5.4.4"), checked against the module source `github.com/labstack/echo/v5@v5.4.7` and a probe test (2026-12-11).

## Version facts

- Import `github.com/labstack/echo/v5`, middleware `github.com/labstack/echo/v5/middleware`. Latest v5.4.7.
- Echo's own `go.mod`: `go 1.25.0`. Our new-module default (1.27.3) meets it.
- v4 (`github.com/labstack/echo/v4`, latest v4.16.6): bug fixes until 2026-12-31, security fixes until 2027-12-31. Do not start new work on v4.
- External modules use the `/v5` suffix too: `github.com/labstack/echo-jwt/v5`, `github.com/labstack/echo-otel/v5`.
- **The docs have stale v4 snippets.** The rate-limiter page shows `&echo.HTTPError{Code, Message, Internal: err}`; v5.4.7 has no `Internal` field (the wrapped error is unexported, set through `.Wrap(err)`). Build every sample before it goes in a skill.

## Core types

| Thing | v5 |
|---|---|
| Handler | `func(c *echo.Context) error` (`echo.HandlerFunc`). `*echo.Context` is a pointer to a struct, like Fiber v2's `*fiber.Ctx` |
| Middleware | `func(next echo.HandlerFunc) echo.HandlerFunc` (`echo.MiddlewareFunc`) |
| Error handler | `e.HTTPErrorHandler = func(c *echo.Context, err error)` (no return value) |
| Validator | `e.Validator` implements `Validate(i any) error`; call `c.Validate(&req)` |
| Logger | `e.Logger` and `c.Logger()` are `*slog.Logger` |
| Response | `c.Response()` is `http.ResponseWriter`; `echo.UnwrapResponse(c.Response())` gives `*echo.Response` with `.Status`, `.Committed`, `.Before`, `.After` |
| Request context | read `c.Request().Context()`; replace with `c.SetRequest(c.Request().WithContext(ctx))`. There is no `c.Context()` and no `SetUserContext` |
| Per-request values | `c.Set(k, v)` / `c.Get(k) any`; typed `echo.ContextGet[T](c, k) (T, error)` |
| Config at creation | `echo.New()` then set fields, or `echo.NewWithConfig(echo.Config{...})` with Logger, HTTPErrorHandler, Binder, Validator, IPExtractor, SchemeExtractor, Filesystem, ... |
| Start | `e.Start(":8080")`, or `echo.StartConfig{Address, GracefulTimeout}.Start(ctx, e)` for graceful shutdown with `signal.NotifyContext` |
| Pre-routing middleware | `e.Pre(...)` (method override, rewrite, trailing slash, HTTPS redirect) |

## Fiber v2 sample → Echo v5

| Fiber v2 (sibling skill samples) | Echo v5 |
|---|---|
| `*fiber.Ctx` | `*echo.Context` |
| `fiber.Handler` (middleware) | `echo.MiddlewareFunc` (wraps `next`), `c.Next()` → `next(c)` |
| `c.Params("id")` | `c.Param("id")`; typed `echo.PathParam[int](c, "id")` |
| `c.Query("k")` | `c.QueryParam("k")`; typed `echo.QueryParam[int](c, "k")`; default `c.QueryParamOr("k", "1")` |
| `c.QueryInt(k, def)` | `echo.QueryParam[int](c, k)` + own default, or `QueryParamsBinder` |
| `c.BodyParser(&req)` | `c.Bind(&req)` (see Binding) or `echo.BindBody(c, &req)` |
| `c.QueryParser(&q)` | `echo.BindQueryParams(c, &q)` (tag `query`) |
| `c.ParamsParser(&p)` | `echo.BindPathValues(c, &p)` (tag `param`) |
| `c.Status(code).JSON(v)` | `c.JSON(code, v)` |
| `c.SendStatus(204)` | `c.NoContent(204)` |
| `fiber.Map{...}` | `map[string]any{...}` |
| `c.Locals("k", v)` / `c.Locals("k")` | `c.Set("k", v)` / `c.Get("k")` |
| `c.Get("Header")` (request header) | `c.Request().Header.Get("Header")` — **`c.Get` means context values in Echo** |
| `c.Set("Header", v)` (response header) | `c.Response().Header().Set("Header", v)` — **`c.Set` means context values in Echo** |
| `c.UserContext()` | `c.Request().Context()` |
| `c.SetUserContext(ctx)` | `c.SetRequest(c.Request().WithContext(ctx))` |
| `c.Context()` (passed to a service) | `c.Request().Context()` |
| `c.IP()` | `c.RealIP()` |
| `c.Method()`, `c.Path()` | `c.Request().Method`, `c.Request().URL.Path`; route pattern is `c.Path()` |
| `c.Response().StatusCode()` | `echo.UnwrapResponse(c.Response())` → `.Status` |
| `c.FormFile("f")` | `c.FormFile("f")` (same); many files `c.MultipartForm()` |
| `c.SendStream(r)` | `c.Stream(code, contentType, r)` |
| `c.Attachment(name)` + send | `c.Attachment(file, name)` / `c.Inline(file, name)` / `c.File(file)` |
| `c.Cookies("n")` / `c.Cookie(&fiber.Cookie{})` | `c.Cookie("n") (*http.Cookie, error)` / `c.SetCookie(&http.Cookie{})` |
| `app.Get/Post/...` | `e.GET/POST/PUT/PATCH/DELETE` (upper case) |
| `app.Group("/api", mw)` | `e.Group("/api", mw)` |
| `fiber.New(fiber.Config{ErrorHandler: h})` | `e := echo.New(); e.HTTPErrorHandler = h` |
| `*fiber.Error` | `*echo.HTTPError` / sentinel `echo.ErrNotFound` etc.; match with `echo.HTTPStatusCoder` |
| `app.Test(req, -1)` | `rec := httptest.NewRecorder(); e.ServeHTTP(rec, req)` |
| `app.Listen(addr)` | `e.Start(addr)` or `StartConfig.Start` |

## Fiber v3 → Echo v5

`assets/v3/` is the newest starter, so `assets/echo/` is best written from it. Every call in `assets/v3/` and in `references/v3.md`, checked against the Echo v5.4.7 source:

| Fiber v3 | Echo v5 | Note |
|---|---|---|
| `fiber.Ctx` (interface, by value) | `*echo.Context` (pointer to struct) | v3 → Echo goes back to a pointer, like v2 |
| `c.Context()` (a `context.Context`) | `c.Request().Context()` | |
| `c.SetContext(ctx)` | `c.SetRequest(c.Request().WithContext(ctx))` | |
| `fiber.Ctx` passed as a `context.Context` | not possible | `*echo.Context` has no `Deadline/Done/Err/Value`: passing `c` to a service does not compile, which is good |
| `c.RequestCtx()` (fasthttp) | `c.Request()` (`*http.Request`) | Echo is `net/http`; no fasthttp |
| `c.RequestCtx().QueryArgs().Has(k)` (`queryInt` in `pagination.go`) | `c.QueryParams().Has(k)` | |
| `fiber.Query[int](c, k, def)` | `echo.QueryParamOr[int](c, k, def)` | **Better than v3:** absent → def, invalid (`?page=abc`) → `BindingError`, not a silent fallback. Wrap it into our 422 |
| `fiber.Params[int](c, k, 0)` | `echo.PathParam[int](c, k)` / `echo.PathParamOr` | |
| `c.Bind().Body(&req)` | `c.Bind(&req)` on POST/PUT/PATCH, or `echo.BindBody(c, &req)` | |
| `c.Bind().Query(&q)` (tag `query`) | `echo.BindQueryParams(c, &q)` (tag `query`, same) | |
| `c.Bind().URI(&p)` (tag `uri`) | `echo.BindPathValues(c, &p)` (tag **`param`**) | tag name changes |
| `c.Bind().Cookie(&ck)` | no cookie binder; `c.Cookie(name)` per cookie | |
| `*fiber.BindError` (400, in `ErrorHandler`) | `echo.ErrBadRequest.Wrap(err)` → `*echo.HTTPError` with 400 | the handler's `case` for BindError becomes the `HTTPStatusCoder` case; keep the bind text server-side |
| `*fiber.Error` (404, 405, 413) | `*echo.HTTPError` and the `echo.Err*` sentinels | match both with `echo.HTTPStatusCoder` |
| `fiber.ErrorHandler`: `func(c fiber.Ctx, err error) error` | `func(c *echo.Context, err error)` | **returns nothing**: write the body, log a write failure, return |
| `fiber.Config{StructValidator: ...}` (we say do not use) | `e.Validator` (same advice: do not plug ours in) | |
| `c.Locals(k)`, `c.Locals(k, v)` | `c.Get(k)`, `c.Set(k, v)`; typed `echo.ContextGet[T](c, k)` | |
| `c.Get("Authorization")` (request header) | `c.Request().Header.Get("Authorization")` | `middleware/auth.go`; **`c.Get` exists in Echo with another meaning** |
| `c.Path()` (request path) | `c.Request().URL.Path` | `logging.go` uses it for `/health`; **`c.Path()` in Echo is the route pattern** |
| `c.Route().Path` (route pattern) | `c.Path()` (or `c.RouteInfo().Path`) | |
| `c.Response().StatusCode()` | `echo.UnwrapResponse(c.Response())` → `.Status`, or the error's `HTTPStatusCoder` when `next` returned an error | |
| `c.Status(code).JSON(v)` | `c.JSON(code, v)` | |
| `c.Redirect().To(url)` / `.Back()` / `.Route(name)` | `c.Redirect(code, url)`; back = `Referer` header by hand; route = `c.RouteInfo().Reverse(...)` / `e.Reverse` | code is required |
| `requestid.New(requestid.Config{Generator: fiberutils.UUIDv4})` | `middleware.RequestIDWithConfig(middleware.RequestIDConfig{Generator: uuid.NewString, RequestIDHandler: ...})` | Echo's default is a 32-char random string, not a UUID, same reason as v3. Go has no stdlib UUID (1.26 here): `github.com/google/uuid` |
| `requestid.FromContext(c)` | id passed to `RequestIDHandler(c, id)`, or `c.Response().Header().Get(echo.HeaderXRequestID)` | |
| `helmet.New()` | `middleware.Secure()` | |
| `cors.New(cors.Config{AllowOrigins: ...})` | `middleware.CORS(origins...)` / `CORSWithConfig` | |
| `fiber.Config{ReadTimeout, WriteTimeout, IdleTimeout}` | `StartConfig.BeforeServeFunc: func(s *http.Server) error { s.ReadTimeout = ...; return nil }` | no timeout fields on Echo itself |
| `app.Listen(addr, fiber.ListenConfig{GracefulContext: ctx, ShutdownTimeout, DisableStartupMessage})` | `echo.StartConfig{Address, GracefulTimeout, HideBanner: true, HidePort: true}.Start(ctx, e)` | `ctx` from `signal.NotifyContext`, same as now |
| `fiber.Map` | `map[string]any` | |
| `app.Get`, `app.Group`, `app.Use` | `e.GET`, `e.Group`, `e.Use` | |
| pooled `fiber.Ctx`: do not keep it after the handler returns | Echo pools `Context` too (`contextPool sync.Pool`) | the same rule holds |
| Go floor 1.26 (Fiber v3) | Go floor 1.25 (Echo v5) | |

What v3 → Echo changes that v2 → Echo does not: the pointer comes back, the `Bind()` builder becomes package functions, the `uri` tag becomes `param`, the router's error types and the `ErrorHandler` signature change, and the fasthttp escape hatch (`RequestCtx`) is gone because Echo is `net/http`.

Several Fiber names still exist in Echo with a different meaning (`c.Get`, `c.Set`, `c.Path`). A mechanical rename of those compiles and is wrong. Every other leftover Fiber call fails to compile: `c.Status`, `c.Context`, `c.BodyParser`, `c.Locals`, `c.Params`, `c.Query` do not exist on `*echo.Context`.

## Binding (verified in source and probe)

- `c.Bind(&dst)` order: path params (fields tagged `param`) → query params **only for GET, DELETE, HEAD, QUERY** → body by Content-Type (JSON, XML, form). Each step overwrites the previous.
- A POST/PUT/PATCH with `?role=admin` does not fill a `json:"role"` field (probe: `bound={Name:a Role:}`). Query, path, header and form need an explicit tag; JSON falls back to the field name like `encoding/json`.
- Headers are never bound by `c.Bind`; use `echo.BindHeaders`.
- Single-source binders: `echo.BindBody`, `echo.BindQueryParams`, `echo.BindPathValues`, `echo.BindHeaders`. Fluent: `echo.QueryParamsBinder(c).Int64("length", &n).BindError()`.
- Empty body (`ContentLength == 0`) binds nothing and returns nil.
- Malformed JSON returns `echo.ErrBadRequest.Wrap(err)`: status 400, and `err.Error()` is `code=400, message=Bad Request, err=invalid character 'b' ...` (probe). **The error text carries decoder detail; the error handler must build the body from the status, never from `err.Error()`.**
- Our rule stays: bind into a DTO, then `utils.ValidateRequest` (422 field errors). Bind failure 400, validation 422. Do not plug the validator into `c.Bind`. Docs' sample `CustomValidator` returns 400 for validation failures; we keep 422 by calling our own validator explicitly.
- Security note from the docs matches ours: never bind into a business struct (mass assignment).

## Errors

- Handlers and middleware return errors; one `e.HTTPErrorHandler` writes the body.
- `echo.NewHTTPError(code, msg)`; sentinels `ErrBadRequest`, `ErrUnauthorized`, `ErrForbidden`, `ErrNotFound`, `ErrMethodNotAllowed`, `ErrRequestTimeout`, `ErrStatusRequestEntityTooLarge`, `ErrUnsupportedMediaType`, `ErrTooManyRequests`, `ErrInternalServerError`, ...; `.Wrap(err)` keeps the cause for `errors.Is/As`.
- Status lookup: `var sc echo.HTTPStatusCoder; errors.As(err, &sc)`. Our typed errors can implement `StatusCode() int` too, or the handler maps them first (as the Fiber `ErrorHandler` does).
- Check `echo.UnwrapResponse(c.Response())` → `.Committed` first; if the response was already sent, return.
- Router 404/405 arrive as `echo.ErrNotFound` / `echo.ErrMethodNotAllowed` (probe: `err=Not Found`), so the same handler formats them in our body shape.
- Default handler answers `{"message": ...}` and 500 for plain errors. We replace it.
- `Recover` middleware turns panics into errors for the central handler.

## Logging and request id

- `middleware.RequestID()` reads `X-Request-Id` or generates one (32 random chars) and sets the response header. `RequestIDConfig.RequestIDHandler func(c, id)` is the hook to put the id into the logger/context. Read it later with `c.Response().Header().Get(echo.HeaderXRequestID)`.
- `middleware.RequestLoggerWithConfig(RequestLoggerConfig{LogValuesFunc: ..., LogStatus, LogURI, LogLatency, LogRequestID, LogRemoteIP, LogMethod, LogRoutePath, HandleError})`. `LogValuesFunc` is required (panics without it). Use zap inside it; Echo does not care which logger.
- `LogStatus` without `HandleError`: status comes from the returned error's `HTTPStatusCoder`; a plain error has no status yet. With `HandleError: true` the global error handler writes the response first, so the logged status is the real one, and no middleware above can change it afterwards. For our "handler returns the error, the request log line carries it as `err`" rule: `HandleError: true`, log `v.Error`.
- Our own `RequestLogger` middleware (zap, request-scoped logger in context) is also fine: `err := next(c)`, then status via `HTTPStatusCoder` or `UnwrapResponse`, exactly as the cookbook `Stats.Process` does.
- Never use `c.Logger()` / `e.Logger` (slog) in our code; the project logs with zap. Set `e.Logger` to an slog handler over zap only if Echo's own messages must join our stream.

## Auth

- Our `backend-auth` writes its own middleware; it does not need `echo-jwt`. `echo-jwt` answers **400** for a missing header and 401 for a bad token, which breaks our "one 401 for every failure" rule unless `ErrorHandler` is set. Keep our own middleware: read `Authorization`, verify, `c.Set("user_id", ...)`, `c.Set("role", ...)`, return a typed 401.
- Role gate: middleware reading `c.Get("role")` (or `echo.ContextGet[string]`), fails closed with 403.
- Login rate limit: `middleware.RateLimiterWithConfig(RateLimiterConfig{Store: middleware.NewRateLimiterMemoryStoreWithConfig(RateLimiterMemoryStoreConfig{Rate, Burst, ExpiresIn}), IdentifierExtractor: func(c) (string, error) { return c.RealIP(), nil }, DenyHandler: ... return errors.TooManyRequests(...)})`. Rate is per second (float), not "N per window" like Fiber's limiter: 10 per minute is `Rate: 10.0/60, Burst: 10`. Default deny is `ErrRateLimitExceeded` (429), extractor failure 403. In-memory store, per instance.
- Mount on the route: `e.POST("/auth/login", h.Login, LoginLimiter())` (route-level middleware is the 3rd+ argument).
- Session cookies: `c.Cookie`, `c.SetCookie(&http.Cookie{HttpOnly, Secure, SameSite})`. The gorilla/sessions recipe is optional; our session-db design keeps its own token table.

## Client IP and scheme (security)

- **v5 since v5.1.0: `c.RealIP()` uses the direct peer address by default** and ignores `X-Forwarded-For` (probe: XFF `6.6.6.6` spoof → `192.0.2.1`). Safe without a proxy.
- Behind a proxy: `e.IPExtractor = echo.ExtractIPFromXFFHeader(echo.TrustIPRange(lbRange), ...)` or `echo.ExtractIPFromRealIPHeader(...)`. Default trust: loopback, link-local, private. Without it, behind a proxy every client shares the proxy's IP, so the login rate limit becomes one counter for everyone (same failure the Fiber skill warns about).
- v4 is the opposite: trusts XFF from anyone by default. One more reason to refuse v4.
- Scheme (`c.Scheme()`): forwarded-proto headers trusted only from private/loopback peers since v5.4.0. Public proxies (Cloudflare, GCP LB) need `e.SchemeExtractor = echo.ExtractSchemeFromHeaders(echo.TrustIPRange(...))`, else HTTPS redirect loops and no HSTS.

## Other middleware worth knowing

- `BodyLimit(bytes)`: 413, checks header and actual bytes read. Use for upload routes instead of Fiber's `BodyLimit` config.
- `ContextTimeout(d)`: cancels `c.Request().Context()`; handlers and repositories that honour ctx stop early.
- `CORS(origins...)` / `CORSWithConfig`; panics on `*` + `AllowCredentials`.
- `Secure()`, `CSRF()` (Sec-Fetch-Site first, token fallback), `Gzip()`, `Decompress()` (100 MB zip-bomb cap), `BodyDump` (debug only), `KeyAuth` (400 on missing key), `BasicAuth`, `Static`/`e.Static` (files served by `e.Use(Static)` bypass route guards), `Proxy`, `Rewrite`/`MethodOverride`/trailing slash via `e.Pre`.
- Echo v5 auto-registers 404 routes for groups (`Config.NoGroupAutoRegister404Routes`), so group middleware such as `Auth` also runs for an unknown path under the group: an unauthenticated request to `/api/v1/nope` gets 401, not 404. Note it in the auth route-order rule.
- External: `echo-jwt/v5`, `echo-otel/v5`, `echo-prometheus`, Casbin by hand-written wrapper.

## Testing

- `httptest.NewRequest` + `httptest.NewRecorder()`; whole app: `e.ServeHTTP(rec, req)`; single handler: `c := e.NewContext(req, rec)`, then `h.Create(c)`.
- Path params on a bare context: `c.SetPathValues(echo.PathValues{{Name: "id", Value: "1"}})`.
- `github.com/labstack/echo/v5/echotest`: `echotest.ContextConfig{Headers, JSONBody, PathValues, MultipartForm}.ToContextRecorder(t)` or `.ServeWithHandler(t, handler)`.
- `httptest.NewRequest` sets `RemoteAddr` to `192.0.2.1:1234`; rate-limit tests that need distinct clients set `req.RemoteAddr`.
- Calling a handler directly skips `HTTPErrorHandler`: the test sees the returned error, not the JSON body. Auth tests that assert the body must go through `e.ServeHTTP`.

## Corrections to what was said earlier in the session

- "c.Bind lets `?role=admin` into the DTO": wrong for POST/PUT/PATCH; query is bound only on GET/DELETE/HEAD. On GET list endpoints `c.Bind` does read query fields, which is what a filter DTO wants.
- "RealIP trusts X-Forwarded-For without IPExtractor": true for v4 only. v5 uses the direct peer.
