# Fiber v2 (existing projects)

Latest patch on this major: check with `go list -m -versions github.com/gofiber/fiber/v2` (v2.52.16 on 2026-12-25). A module that already requires v2 stays on v2. Do not install v3 or Echo into it. A new project uses v3.

Import `github.com/gofiber/fiber/v2`. Handlers and helpers take `*fiber.Ctx`.

Starter files: `assets/common/`, `assets/fiber-v2/` and one folder of `assets/response/`. The `http-fiber` files of the sibling skills are written for v3: apply the table below and leave everything else. Then read "Binding" and "`Architecture: package`" in `fiber-v3.md` through the same table. Never read `echo-v5.md` or an `http-echo` file.

| Fiber v3 sample | v2 |
|---|---|
| `github.com/gofiber/fiber/v3` (and `.../v3/middleware/...`) | `github.com/gofiber/fiber/v2` |
| `fiber.Ctx` as a parameter | `*fiber.Ctx` |
| `c.Bind().Body(&req)` | `c.BodyParser(&req)` |
| `c.Bind().Query(&q)` | `c.QueryParser(&q)` |
| `c.Bind().URI(&p)`, tag `uri` | `c.ParamsParser(&p)`, tag `params` |
| `c.Bind().Cookie(&ck)` | `c.CookieParser(&ck)` |
| `c.Context()` | `c.UserContext()` (`c.Context()` on v2 is the fasthttp context: it compiles and loses the request logger) |
| `c.SetContext(ctx)` | `c.SetUserContext(ctx)` |
| `c.RequestCtx()` | `c.Context()` |
| `c.Redirect().To(url)` | `c.Redirect(url)` |
| `app.Test(req, fiber.TestConfig{...})` | `app.Test(req, -1)` |

These stay as written: `c.JSON`, `c.Status`, `c.Query` and `c.Params` (strings), `c.FormFile`, `c.FormValue`, `c.Locals`, `c.Next`, `c.Get`, `c.Set`, `c.Method`, `c.Path`, `c.Route().Path`, `c.Response().StatusCode()`, `fiber.Map`, `fiber.Handler`, `fiber.Router`, `app.Group`, `app.Use`.

A body above `BodyLimit` is refused before any middleware runs: no request line, and the client may see a closed connection instead of the 413.

A failed `c.BodyParser` returns a plain error, which `ErrorHandler` answers with 500: always return `NewBusinessError` for it, as the samples do.
