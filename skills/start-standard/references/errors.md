# Errors and error boundaries

Checked on 1.170.1 (dev and production build).

## Boundaries

- Default for every route: `defaultErrorComponent` in `src/router.tsx`. Per route: `errorComponent`. A missing page: `notFoundComponent` (or `defaultNotFoundComponent`). `reset()` retries the route.
- Errors thrown in `beforeLoad`, a loader or the component are caught by the nearest boundary. A loader that throws gives HTTP **500** on a full page load.

## The message leaks (checked)

A loader or server function that throws `new Error('internal: pg password=... host=10.0.0.5')` put the **full message in the HTML** with the built-in `ErrorComponent` *(dev and production)*. With a custom `defaultErrorComponent` that shows only "Something went wrong", the text was **still in the page**: the router serializes the error into its hydration data (`new Error("...")` inside the page script) *(checked in dev)*.

So hiding the message in the component is not enough. Rules:

1. Never let an upstream message reach a throw. In a server function catch the Go API or database error, log it with `log.error({ err }, ...)`, and throw a fixed, safe error (`new Error('Request failed')`, or the code of the `AppError`, which the UI maps to a translation). A write returns the `AppError` as data instead (`failForm`, `start-server-functions` → `references/auth-bff.md`): a thrown error keeps only its message.
2. Throw only data the user may read: a code, a field name, a safe sentence.
3. `defaultErrorComponent` shows a translated generic text and a retry button (`reset`). It does not print `error.message`, `error.stack` or the digest.
4. Auth failures from `globalAuth` already use a fixed message. Keep it so.
5. A Zod `.validator()` failure reaches the browser as a raw JSON list of issues *(checked)*. Do not print it; show a generic "check the form" text and validate with the same schema in the form first.
6. A route that expects `404` or `403` from the API throws `notFound()` or `redirect`, not a raw error.

Review: grep the diff for `throw new Error(` that includes a variable from a response or a caught error.

## Render errors

A render error on the server can return HTTP 200 with an empty shell *(checked earlier)*. Check the boundary by hitting a route that throws on the server and reading both the status and the body.
