# Action Client Reference — `src/core/safe-action.ts`

Everything that applies to *every* mutation lives here: session handling, role checks, logging, and the single place where a server-side error is turned into something the browser is allowed to see.

Logging in this file follows the `structured-logging` contract (field names, levels, redaction) — read that skill before changing what gets logged or at what level. This file just shows where in the action pipeline those log lines belong.

## Contents

1. [The full file](#1-the-full-file)
2. [Server-side ky](#2-server-side-ky-no-localstorage)
3. [Mapping backend 422s to field errors](#3-mapping-backend-422s-to-field-errors)
4. [Role and permission middleware](#4-role-and-permission-middleware)
5. [Typing the server error union](#5-typing-the-server-error-union)
6. [Per-action overrides](#6-per-action-overrides)
7. [Standalone / reusable middleware](#7-standalone--reusable-middleware)
8. [Client options reference](#8-client-options-reference)

---

## 1. The full file

```ts
// src/core/safe-action.ts
import { createSafeActionClient, returnServerError } from 'next-safe-action'
import { HTTPError, NetworkError, TimeoutError } from 'ky'
import { z } from 'zod'
import { clientError, toAppError, type AppError } from '@/core/api/api-error'   // frontend-i18n references/api-errors.md
import { getServerToken } from '@/core/api/server-token'
import { getLogger } from '@/lib/log-context'   // structured-logging — request-bound logger

/**
 * AppError ({ status, code, text, fields }) is the only error shape that crosses the
 * server→client boundary; useErrorText turns it into the user's language.
 *
 * Typed alias for `returnServerError`. Prefer this everywhere: the bare function infers
 * its type from the argument, so a wrong shape would compile.
 */
export const returnAppError: (e: AppError) => never = returnServerError

export const actionClient = createSafeActionClient({
  defineMetadataSchema: () => z.object({ actionName: z.string() }),
  defaultValidationErrorsShape: 'flattened',
  handleServerError: async (error, { metadata }): Promise<AppError> => {
    // Deliberately not logging `clientInput` — it's the raw payload and may carry a
    // password or token. `structured-logging`'s redaction rules apply to actions too.
    const log = await getLogger()
    const action = metadata?.actionName

    if (error instanceof HTTPError) {
      // error.data is the parsed body (ky 2). ky reads the body itself, so error.response.json() fails.
      const appError = toAppError(error.response.status, error.data)

      // 5xx is ours; 4xx is usually an expected rejection the backend already logged.
      if (appError.status >= 500) log.error({ err: error, event: 'action.error', action }, 'action failed')
      else log.warn({ event: 'action.rejected', action, status: appError.status, code: appError.code }, 'action rejected')

      return appError
    }

    // No HTTP response at all → DNS/network failure (ky's NetworkError)
    // or ky's own request timeout — the API is unreachable, not a business failure.
    if (error instanceof TimeoutError || error instanceof NetworkError) {
      log.error({ err: error, event: 'action.error', action }, 'action failed: api unreachable')
      return clientError(503, 'UNAVAILABLE')
    }

    log.error({ err: error, event: 'action.error', action }, 'action failed unexpectedly')
    return clientError(500, 'INTERNAL')
  },
}).use(async ({ next, metadata }) => {
  // Timing/audit middleware — runs for every action, public or authenticated.
  const log = await getLogger()
  const started = Date.now()
  const result = await next()
  log.info(
    { event: 'action.call', action: metadata.actionName, duration_ms: Date.now() - started },
    'action completed',
  )
  return result
})

/** Session-bound client. Every action built from it gets a typed `ctx.token`. */
export const authAction = actionClient.use(async ({ next }) => {
  const token = await getServerToken()   // src/core/api/server-token.ts — see below
  if (!token) {
    returnAppError(clientError(401, 'UNAUTHENTICATED'))
  }
  return next({ ctx: { token } })
})
```

**Why `returnAppError` and not `throw new Error('Unauthorized')`** in the auth middleware: a thrown error goes through `handleServerError` and comes out as a generic `INTERNAL`, which tells the user nothing. `returnAppError` bypasses the handler and delivers the exact status the client can act on (e.g. redirect to `/login`).

Middleware ordering matters and reads top-down: logging wraps auth, auth wraps validation, validation wraps your code. Each layer may run code *before* and *after* `await next()`.

---

## 2. Server-side ky (no `localStorage`)

Next.js uses **`ky`** here, not the Vite project's Axios — `ky` is built on native `fetch`, so server-side calls automatically compose with Next's own `fetch` patching (the Data Cache, `next: { revalidate, tags }`) instead of bypassing it the way Axios's Node `http` transport does. Install with `bun add ky`.

The Vite `axiosInstance` attaches the token in a request interceptor that reads `localStorage`. Server Actions run in Node — there is no `localStorage`, and there is no ambient "current user" either. Two changes:

**a. The token must be in a cookie**, not `localStorage`, so the server can read it. Set it (`httpOnly`, `secure`, `sameSite: 'lax'`) in the login action or a route handler.

**b. The server `ky` instance carries no auth hook.** The action passes the token explicitly:

```ts
// src/core/api/server-ky.ts
import 'server-only'
import ky from 'ky'

export const serverKy = ky.create({
  prefix: process.env.API_BASE_URL, // server-only env var — no NEXT_PUBLIC_ prefix
  timeout: 30_000,
  retry: {
    limit: 2,
    // Idempotent methods only — ky's own default already excludes post/patch,
    // written out here so it's a deliberate choice, not an unread default.
    // A Server Action's create/update must never be silently replayed.
    methods: ['get', 'put', 'delete'],
    statusCodes: [408, 429, 500, 502, 503, 504],
  },
})
```

> **ky 2** (checked on 2.3.0). A project still on ky 1 writes `prefixUrl` for `prefix`, gets the error body with `await error.response.clone().json()` because `error.data` does not exist, and catches `TypeError` where ky 2 throws `NetworkError`.
>
> **Paths have no leading slash.** Keep endpoint constants slash-free (`'your-features'`, not `'/your-features'`) for the Next.js services; the Vite project's `YOUR_FEATURE_ENDPOINTS` (leading-slash style, matching Axios's `baseURL`) isn't reusable as-is here.
>
> **No global interceptor for the token** (unlike `axiosInstance`, which reads `localStorage` in a request interceptor): there's no per-server-process "current user," so nothing should attach a token at the client level. Auth is attached **per request** instead — see `withAuth` below.

```ts
// src/core/api/server-token.ts
import 'server-only'
import { cookies } from 'next/headers'
import { STORAGE_KEYS } from '@/shared/constants'

/** Read the access token from the request cookies. Usable from any server context. */
export async function getServerToken() {
  return (await cookies()).get(STORAGE_KEYS.ACCESS_TOKEN)?.value
}
```

The `authAction` middleware above uses this helper; so do Server Components that prefetch or `await` a service directly.

```ts
// src/core/api/server-ky.ts (continued)
/**
 * One extended ky instance per request, carrying the caller's token.
 * `.extend()` is ky's composition primitive — prefer it over spreading a
 * `{ headers }` object into every call, which is easy to forget on one method
 * and drifts as more per-request options (locale header, request id) show up.
 */
export const withAuth = (token: string) =>
  serverKy.extend({ headers: { Authorization: `Bearer ${token}` } })
```

```ts
// features/your-feature/services/your-feature.service.ts
import 'server-only'
import { withAuth } from '@/core/api/server-ky'
import { YOUR_FEATURE_ENDPOINTS } from '../constants'

export const yourFeatureService = {
  getAll(params: YourFeatureFilterParams, token: string) {
    return withAuth(token)
      .get(YOUR_FEATURE_ENDPOINTS.BASE, { searchParams: params })
      .json<YourFeaturesResponse>()
  },
  create(payload: CreateYourFeatureInput, token: string) {
    return withAuth(token).post(YOUR_FEATURE_ENDPOINTS.BASE, { json: payload }).json()
  },
  update(id: number, payload: UpdateYourFeatureInput, token: string) {
    return withAuth(token).put(YOUR_FEATURE_ENDPOINTS.DETAIL(id), { json: payload }).json()
  },
  async delete(id: number, token: string) {
    await withAuth(token).delete(YOUR_FEATURE_ENDPOINTS.DETAIL(id)) // 204: no body to parse
  },
}
```

Three Axios habits that don't carry over:

- **No `{ params }` option** — ky calls it `searchParams`.
- **No separate `data` argument** — the request body goes in the options object as `json` (ky serializes it and sets the content-type header).
- **No auto-parsed `.data`** — every call ends in `.json<T>()` (or `.text()`), since ky's methods return a `KyResponse` promise, not an already-parsed body.

`.extend()` merges options rather than replacing them (headers, hooks, and `searchParams` all merge; everything else overrides), so `withAuth(token)` still inherits `serverKy`'s `prefix`, `timeout`, and `retry`.

The `import 'server-only'` line turns an accidental import from a client component into a build error instead of a leaked API base URL.

The same service is what Server Components `await` for reads, so there's exactly one place per feature that knows the API shape — same as the Vite project.

---

## 3. Mapping backend 422s to field errors

The Go API answers a 422 with `errors[]`: `{ "field": "email", "tag": "email", "message": "..." }` (`backend-error-validation`; the same on both response standards). Left alone, those land in a toast. Mapped, they land under the right input.

```ts
// src/shared/utils/action-errors.ts
import { HTTPError } from 'ky'
import { fieldText, toAppError } from '@/core/api/api-error'

/**
 * Turn a backend 422 into next-safe-action's formatted error object, in the request's language.
 * Always author errors in the *formatted* shape (`{ field: { _errors: [...] } }`);
 * the client's configured shape (flattened here) is applied afterwards.
 * Returns undefined when the error isn't a field-level validation failure,
 * so the caller can rethrow and let handleServerError take it.
 */
type Translator = { (key: string): string; has: (key: string) => boolean }

export function toFieldErrors(error: unknown, t: Translator): Record<string, { _errors: string[] }> | undefined {
  if (!(error instanceof HTTPError) || error.response.status !== 422) return undefined
  const { fields } = toAppError(422, error.data)
  if (fields.length === 0) return undefined

  const out: Record<string, { _errors: string[] }> = {}
  for (const f of fields) {
    const text = fieldText(f, (key) => (t.has(key) ? t(key) : undefined))
    out[f.field] = { _errors: [...(out[f.field]?._errors ?? []), text] }
  }
  return out
}
```

Used in the action:

```ts
try {
  return await yourFeatureService.create(parsedInput, ctx.token)
} catch (error) {
  const fieldErrors = toFieldErrors(error, await getTranslations())
  if (fieldErrors) return returnValidationErrors(schema, fieldErrors)
  throw error
}
```

The texts are already in the user's language (`errors.field.<tag>`, or the server's sentence when the key is missing): show them as they are, without another `t()`.

> `returnValidationErrors` throws internally. Call it in the `catch`, or outside any `try` whose `catch` would swallow it.

---

## 4. Role and permission middleware

Two ways, depending on whether the rule is per-client or per-action.

**Per-client** — a whole family of actions requires a role:

```ts
export const adminAction = authAction.use(async ({ next, ctx }) => {
  const user = await getUserFromToken(ctx.token)   // cached per request
  if (user.role !== 'admin') {
    returnAppError(clientError(403, 'FORBIDDEN'))
  }
  return next({ ctx: { user } })   // merges with { token }
})
```

**Per-action via metadata** — one middleware, declarative per action:

```ts
// client
defineMetadataSchema: () => z.object({
  actionName: z.string(),
  requiredRole: z.enum(['user', 'admin']).optional(),
})

// middleware
.use(async ({ next, ctx, metadata }) => {
  if (metadata.requiredRole) {
    const user = await getUserFromToken(ctx.token)
    if (user.role !== metadata.requiredRole) {
      returnAppError(clientError(403, 'FORBIDDEN'))
    }
  }
  return next()
})

// action
.metadata({ actionName: 'deleteYourFeature', requiredRole: 'admin' })
```

**Ownership checks need the parsed input**, so they belong in `.useValidated()`, which runs *after* validation and receives typed `parsedInput`:

```ts
export const updatePost = authAction
  .metadata({ actionName: 'updatePost' })
  .inputSchema(z.object({ postId: z.string() }))
  .useValidated(async ({ parsedInput, ctx, next }) => {
    const post = await postService.getById(parsedInput.postId, ctx.token)
    if (post.authorId !== ctx.user.id) {
      returnAppError(clientError(403, 'NOT_OWNER'))
    }
    return next({ ctx: { post } })
  })
  .action(async ({ ctx }) => { /* ctx.post is typed */ })
```

Chaining rules TypeScript enforces: `.useValidated()` requires a prior `.inputSchema()`, and no `.use()` or `.inputSchema()` may follow it. Order is always `use → inputSchema → useValidated → action`.

---

## 5. Typing the server error union

`result.serverError`'s type on the client is inferred from `handleServerError`'s **return type**. Annotating it (`: AppError` above) is what makes `error.serverError.status` autocomplete and narrow in the component. Without the annotation you get `string` and every call site starts guessing.

`returnServerError` is generic and infers from its argument, so it does *not* check against that type by itself — which is exactly why `returnAppError` exists. Use it everywhere; the alternatives (`returnServerError<AppError>({…})` or `satisfies AppError`) work but rely on discipline at every call site.

---

## 6. Per-action overrides

| Need | How |
|---|---|
| Nested object fields in the form | `.inputSchema(schema, { handleValidationErrorsShape: (ve) => formatValidationErrors(ve) })` — `flattened` drops anything deeper than one level |
| Let a server error hit an error boundary instead of a toast | `.action(fn, { throwServerError: true })` |
| Server-side side effect on success/failure (audit, analytics) | `.action(fn, { onSuccess, onError, onSettled, onNavigation })` — these run on the server and are guaranteed to complete |
| Validate what the action returns | `.outputSchema(z.object({ id: z.number() }))` — useful when the Go API's response shape is the contract you care about |
| Extra argument that isn't user input (e.g. an id bound at render) | `.bindArgsSchemas([z.string().uuid()])` then `action.bind(null, id)` |

---

## 7. Standalone / reusable middleware

When the same middleware is needed on clients with different context types, `createMiddleware` keeps it typed:

```ts
import { createMiddleware } from 'next-safe-action'

export const rateLimit = createMiddleware<{ ctx: { token: string } }>().define(
  async ({ next, ctx }) => {
    await assertWithinRateLimit(ctx.token)
    return next()
  }
)

export const sensitiveAction = authAction.use(rateLimit).metadata({ /* … */ })
```

The generic declares what the middleware *requires* from context; clients that don't provide it fail to compile.

---

## 8. Client options reference

| Option | Type | Notes |
|---|---|---|
| `handleServerError` | `(error, { clientInput, bindArgsClientInputs, ctx, metadata }) => ServerError` | Runs for every thrown error, even when the final result ends up carrying `validationErrors` instead — so it's the reliable place for logging/Sentry. Default logs and returns `DEFAULT_SERVER_ERROR_MESSAGE`. |
| `defineMetadataSchema` | `() => Schema` | Once defined, `.metadata()` is mandatory before `.action()`. |
| `defaultValidationErrorsShape` | `'formatted' \| 'flattened'` | `formatted` (default) mirrors schema nesting with `_errors`; `flattened` gives `{ formErrors, fieldErrors }`. |
| `throwValidationErrors` | `boolean` | Throw instead of returning. Rarely wanted — validation errors are UI data, not exceptions. |

Chainable methods, in legal order: `.use()` → `.metadata()` → `.inputSchema()` → `.useValidated()` → `.outputSchema()` / `.bindArgsSchemas()` → `.action()` or `.stateAction()`.

Every chainable call returns a **new** client — `actionClient` is never mutated by `authAction`, which is what makes the hierarchy safe.
