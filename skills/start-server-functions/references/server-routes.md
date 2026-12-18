# Server routes (HTTP endpoints)

A server route is a file in `src/routes/` with a `server.handlers` block. Use it only for what a server function cannot do: a webhook, a file download, `sitemap.xml`, `robots.txt`, a callback that another system calls. Everything the app's own screens call stays a server function.

```ts
// src/routes/api.webhook.ts  ->  /api/webhook
export const Route = createFileRoute('/api/webhook')({
  server: {
    middleware: [authOrSignatureMiddleware],   // runs for every handler below
    handlers: {
      POST: async ({ request }) => Response.json({ ok: true }),
    },
  },
})
```

File names follow the router rules: `users.$id.ts` is `/users/$id`, `sitemap[.]xml.ts` is `/sitemap.xml`, `$.ts` is a splat (`params._splat`). A path may have only one handler file.

## The CSRF gap (checked)

The `createCsrfMiddleware` you put in `src/start.ts` with `filter: ctx.handlerType === 'serverFn'` protects **server functions only**. A cross-origin `POST /api/echo` with `Origin: https://evil.example` and `Sec-Fetch-Site: cross-site` returned **200 and ran the handler** *(checked, dev and production build)*.

For every server route that changes data or uses the session cookie, add the middleware on the route:

```ts
server: { middleware: [createCsrfMiddleware()], handlers: { POST: ... } }
```

With it: cross-site POST `403`, POST with no headers `403`, same-origin POST `200` *(checked)*.

Exception: a webhook called by another server has no `Origin`. Do not use the CSRF middleware there. Verify a signature or a shared secret in a route middleware instead, and say so in the plan.

## Group routes with a pathless layout (checked)

Server routes follow the router tree, so one layout can protect a group:

```ts
// src/routes/_api.tsx   (pathless layout; children live in src/routes/_api/)
export const Route = createFileRoute('/_api')({
  server: { middleware: [createCsrfMiddleware(), needSession] },   // runs for every child server route
  component: () => <Outlet />,
})
```

`GET /ping` (file `_api/ping.ts`) with no cookie answered `401`, with a cookie `200`; `GET /open` (outside the layout) answered `200` with no cookie *(checked; the CSRF middleware inside the group was not run)*. Server routes are **not** covered by `globalAuth`, which only wraps server functions: a route outside a protected layout has no auth.

## Rules

1. A server route has the same exposure as a server function: public URL, no automatic auth. Add auth (or signature) middleware to the `server.middleware` array.
2. Writes are `POST`, `PUT`, `PATCH` or `DELETE`, never `GET`.
3. Validate the body (`request.json()` then Zod) before use. Return `Response.json(...)` with a real status code (here a failure is a real `4xx`, not 200).
4. Never return the token or an upstream error body. Set `Cache-Control: private, no-store` on user-specific responses.
5. Do not read `process.env` outside the handler.
6. `sitemap.xml` and `robots.txt` that are public: add `Cache-Control: public, max-age=3600` and no user data.

## Probe

Run the same probe as P3 of `probes.md` against each route that has a write handler: cross-site POST must be `403` (or `401` for a webhook with a bad signature), and the same request with a valid signature or same-origin headers must succeed.
