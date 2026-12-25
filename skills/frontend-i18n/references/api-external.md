# An API that somebody else designed

For `Response: external` in `AGENTS.md`: the backend is not built on `backend-standard` and has its own style. The owner changes nothing. One file on our side turns their answers into the `AppError` of `api-errors.md`, and every screen, form and translation works as with our own backend.

```
their answer (any style) -> api-external.ts -> AppError { status, code, text, fields } -> the rest of the app
```

## 1. Get real answers first

Never guess the shape from the documentation or from a framework's name. Ask the user (or call a test environment they name) for one answer of each kind, with its HTTP status:

1. a success, and a list with its paging fields,
2. a form with a wrong field,
3. a rule that says no (a duplicate, not enough stock),
4. a session that ended, and a wrong password,
5. a server error.

Ask three questions with them: Does it ever answer **HTTP 200 with an error in the body**? Are its messages written **for users**, and in which language? Is there a list of its codes? Save the answers, without tokens or personal data, in `src/core/api/__fixtures__/<name>.json`. A kind nobody can supply is an open question in the plan, not an assumption.

## 2. The adapter

The listing is for one made-up API (`{ "success": false, "error": { "code", "message", "fields": { "email": ["..."] } } }`, sometimes with HTTP 200). Write yours from the fixtures.

```ts
// src/core/api/api-external.ts
import type { ApiFieldError, AppError } from './api-error'

const obj = (v: unknown) => (typeof v === 'object' && v !== null ? v : {}) as Record<string, unknown>
const str = (v: unknown) => (typeof v === 'string' ? v : typeof v === 'number' ? String(v) : '')

/** The one place that knows the shape of this API's errors, taken from the samples in __fixtures__. */
export function toAppError(status: number, body: unknown): AppError {
  const e = obj(obj(body).error)
  const fields: ApiFieldError[] = Object.entries(obj(e.fields)).flatMap(([field, texts]) =>
    (Array.isArray(texts) ? texts : [texts]).map((t) => ({ field, tag: '', message: str(t) })),
  )
  return {
    status,
    code: str(e.code).replaceAll('.', '_') || 'UNKNOWN', // a dot would split the translation key
    text: status >= 500 ? '' : str(e.message), // only because its owner said these texts are for users
    fields,
  }
}

/** The HTTP status each code should have had. Anything else is a 400. */
const STATUS: Record<string, number> = { 'auth.expired': 401, 'form.invalid': 422, 'system.error': 500 }

/** Only for an API that answers 200 with an error in the body: turns that answer into an HTTP error. */
export async function asHttpError(res: Response): Promise<Response> {
  if (!res.ok || !res.headers.get('content-type')?.includes('json')) return res
  const text = await res.clone().text()
  let body: unknown
  try { body = JSON.parse(text) } catch { return res }
  if (obj(body).success !== false) return res
  const status = STATUS[str(obj(obj(body).error).code)] ?? 400
  return new Response(text, { status, headers: { 'content-type': 'application/json' } })
}
```

In `api-error.ts` delete `toAppError` and write `export { toAppError } from './api-external'`; keep the rest. Nothing else imports the adapter, except for `asHttpError`:

| Only when the API answers 200 with an error | Where |
|---|---|
| Next.js | `serverKy`: `hooks: { afterResponse: [({ response }) => asHttpError(response)] }`; ky then throws its `HTTPError` as for any other |
| Start | the end of `send` in `server-api.ts`: `return asHttpError(await fetch(...))` |

Without it such an answer counts as a success, and the screen says "saved" when nothing was saved.

Where the parts usually are, to know what to look for in the samples:

| Style | `code` | `text` | `fields` |
|---|---|---|---|
| RFC 9457 (`application/problem+json`) | the last part of `type`, or an extension such as `code` | `detail` | an extension, often `errors` |
| Laravel | none | `message` | `errors`: `{ "email": ["..."] }` |
| NestJS | none, or a custom one | `message`, a text or a list of texts | the list has no field names: show it as one text |
| Spring | none, or a custom one | none (`error` is only the status text) | a custom one |
| a number (`{ "code": 1001 }`) | the number as text | `message` | |

## 3. What the user sees

- The API has codes: translate them under `common.errors.<code>`, as they are (a dot becomes `_`), in every language.
- It has none: `text`, when its owner says the messages are for users; otherwise leave `text` empty, and the text of the HTTP status is shown. Never compare a message to find out which error it is: ask the owner for a code.
- A field text has no `tag`, so it is shown as the API wrote it. When it is in another language than the screen, show one general text per field instead (`errors.field.invalid`: return that tag from the adapter).
- A 5xx never shows their text.

`python3 <plugin-root>/tools/check-response.py <repo> external` checks that every language has the same codes; it does not check their form.

## 4. Tests

One test per fixture, and the answers nobody expects (a proxy page, `null`, another shape). When the owner changes the style, a new sample goes in and this one file changes.

```ts
// src/core/api/api-external.test.ts
import { expect, test } from 'vitest'
import { asHttpError, toAppError } from './api-external'

// One real answer of each kind, as its owner sent it (secrets removed). Keep them in __fixtures__/*.json.
const ok = { success: true, data: { id: 1 } }
const invalid = { success: false, error: { code: 'form.invalid', message: 'Check the form', fields: { email: ['Not an e-mail', 'Too short'] } } }
const rule = { success: false, error: { code: 'user.email_taken', message: 'This e-mail is taken' } }
const broken = { success: false, error: { code: 'system.error', message: 'ORA-00942: table USERS' } }

const json = (body: unknown, status = 200) => new Response(JSON.stringify(body), { status, headers: { 'content-type': 'application/json; charset=utf-8' } })

test('a rule', () => expect(toAppError(409, rule)).toEqual({ status: 409, code: 'user_email_taken', text: 'This e-mail is taken', fields: [] }))
test('fields', () => expect(toAppError(422, invalid).fields).toEqual([
  { field: 'email', tag: '', message: 'Not an e-mail' }, { field: 'email', tag: '', message: 'Too short' }]))
test('a 5xx shows nothing of theirs', () => expect(toAppError(500, broken).text).toBe(''))
test.each([['html', '<html>'], ['null', null], ['another shape', { msg: 'x' }]])('unexpected: %s', (_, body) =>
  expect(toAppError(502, body)).toEqual({ status: 502, code: 'UNKNOWN', text: '', fields: [] }))
test.each([[invalid, 422], [rule, 400], [broken, 500], [ok, 200]])('200 with %o', async (body, status) => {
  const res = await asHttpError(json(body))
  expect([res.status, await res.json()]).toEqual([status, body])
})
test('not JSON is left alone', async () => expect((await asHttpError(new Response('x'))).status).toBe(200))
```
