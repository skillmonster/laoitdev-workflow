# Advanced server function topics

## Native form that works before hydration (progressive enhancement)

*(checked on a production build)*

```ts
export const loginFormFn = createServerFn({ method: 'POST' })
  .validator((data: unknown) => {
    if (!(data instanceof FormData)) throw new Error('Expected FormData')
    return loginSchema.parse({ email: data.get('email'), password: data.get('password') })
  })
  .handler(async ({ data }) => {
    // ... call the API, setCookie(...)
    throw redirect({ to: '/orders' })        // success: the browser is redirected
  })
```

```tsx
<form method="post" action={loginFormFn.url} encType="multipart/form-data">
  <input name="email" type="email" /> <input name="password" type="password" /> <button>Login</button>
</form>
```

- Posting without JavaScript worked: `307` with `Location: /orders` and the cookie.
- On failure the handler returns normally and the browser shows the raw serialized payload. For a no-JS flow, `throw redirect({ to: '/login', search: { error: 'invalid' } })` instead and render the message from the search param.
- CSRF applies: a browser form sends `Origin` and `Sec-Fetch-Site`, so it passes; a cross-site form does not.
- Use this only when a form really must work without JavaScript. Otherwise use `useServerFn` and keep the fields disabled until `useHydrated()`.

## Cancellation

*(checked)* When the client disconnects, `getRequest().signal` fires `abort` inside the handler:

```ts
import { getRequest } from '@tanstack/react-start/server'

export const slow = createServerFn({ method: 'GET' }).handler(async () => {
  const { signal } = getRequest()
  for (let i = 0; i < 20; i++) {
    await new Promise((r) => setTimeout(r, 250))
    if (signal.aborted) return { aborted: true }
  }
  return { aborted: false }
})
```

Pass `signal` to `fetch` calls to the Go API so the upstream request stops too. The docs also mention passing an `AbortSignal` from the caller; that was not tried.

## Raw responses (docs)

Return a `Response` for binary or custom content types; the call resolves with it. Throw a `Response` to reject with it. A `Response` with a redirect status is followed by the browser before your code sees it: use `redirect()` to send the user elsewhere.

## Streaming (docs)

Return a typed `ReadableStream<T>` or use an `async function*` handler and read it with `for await`. Each chunk keeps its type. Not run here.

## Request and response helpers

`getRequest()`, `getRequestHeader(name)`, `setResponseHeader(name, value)`, `setResponseHeaders(headers)`, `setResponseStatus(code)`, `getCookie`, `setCookie`, `deleteCookie`, all from `@tanstack/react-start/server`.

## Function ids

The id in `/_serverFn/<id>` is a SHA-256 hash by default (it keeps file paths out of URLs). `serverFns.generateFunctionId` changes it; it is experimental, applies to the production build only, and the callback receives `<exportName>_createServerFn_handler`. Allowed characters are ASCII letters, digits, `-`, `.`, `_`, `~`, `$` (docs). Use it for probe builds only.
