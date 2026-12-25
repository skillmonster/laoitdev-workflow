# Errors of the Go API on the client

One file for TanStack Start and Next.js, and for both response standards of the backend (`classic` and `coded`, `backend-standard` "Response router"). The code of an error decides the text; the client never compares or shows a raw `message`.

| Body | `classic` | `coded` |
|---|---|---|
| `code` | `"CONFLICT"` | `"4090101"` |
| `message` | a sentence | a name: `USER_EMAIL_ALREADY_EXISTS`, never shown |
| `detail` | none | the sentence |
| `errors[]` of a 422 | `field`, `tag`, `message` | the same |

An API that somebody else designed (`Response: external`) has neither shape: read `api-external.md` too; only `toAppError` changes.

## The helper

Checked with `vitest` and `tsc`.

```ts
// src/core/api/api-error.ts
export type ApiFieldError = { field: string; tag: string; message: string }

/** What the browser may know about a failed call. Plain data, so it can cross the server boundary. */
export type AppError = {
  status: number // HTTP status of the Go API; the client's own errors use the nearest one
  code: string // the Go body's code: CONFLICT (classic) or 4090101 (coded); a word of ours when Go did not answer
  text: string // the server's sentence, safe to show; empty on a 5xx
  fields: ApiFieldError[] // the errors[] of a 422
}

const isCoded = (code: string) => /^\d{7}$/.test(code)
const str = (v: unknown) => (typeof v === 'string' ? v : '')

/** Reads the error body of either response standard. Anything unexpected becomes UNKNOWN, never raw text. */
export function toAppError(status: number, body: unknown): AppError {
  const b = (typeof body === 'object' && body !== null ? body : {}) as Record<string, unknown>
  const code = str(b.code) || 'UNKNOWN'
  // On coded, message is a name (USER_EMAIL_ALREADY_EXISTS) and the sentence is detail.
  const text = status >= 500 ? '' : str(isCoded(code) ? b.detail : b.message)
  const fields = (Array.isArray(b.errors) ? b.errors : [])
    .map((e) => ({ field: str(e?.field), tag: str(e?.tag), message: str(e?.message) }))
    .filter((e) => e.field !== '')
  return { status, code, text, fields }
}

/** An error of the client's own: the API did not answer, or the call was never made. */
export const clientError = (status: number, code: string): AppError => ({ status, code, text: '', fields: [] })

/** Translation of a key, or undefined when the key does not exist. */
export type Lookup = (key: string) => string | undefined

/** The text for the user: the code's own translation, then the HTTP status, then the server's sentence. */
export function errorText(e: AppError, lookup: Lookup): string {
  const own = lookup(`common.errors.${e.code}`)
  if (own) return own
  const standard = e.status >= 500 || (isCoded(e.code) && e.code.endsWith('00')) || e.text === ''
  const byStatus = standard ? lookup(`errors.http.${e.status}`) : undefined
  if (byStatus) return byStatus
  const text = e.text || lookup('errors.unknown') || 'Error'
  return isCoded(e.code) ? `${text} (${e.code})` : text
}

/** Text to put under one input, by the rule that failed. */
export const fieldText = (f: ApiFieldError, lookup: Lookup): string => lookup(`errors.field.${f.tag}`) ?? f.message
```

`lookup` is the only part that differs between the libraries:

```ts
// react-i18next (Start): const { t, i18n } = useTranslation()
const lookup = (key: string) => (i18n.exists(key) ? t(key) : undefined)

// next-intl (Next.js): const t = useTranslations()
const lookup = (key: string) => (t.has(key) ? t(key) : undefined)
```

Wrap it once as `useErrorText()` in `src/shared/hooks/`, which returns `(e: AppError) => errorText(e, lookup)`, and the same for `fieldText`. A feature calls the hook; it never takes a code apart.

## What the user sees

| Answer | Text | Key |
|---|---|---|
| success | the screen's own text; the code is not needed | the feature's own key |
| a code with a translation | that translation | `common.errors.CONFLICT`, `common.errors.4090101` |
| `coded`, ends in `00`, or any 5xx | by HTTP status | `errors.http.404` |
| no translation yet | the server's sentence; on `coded` followed by the code | |
| nothing usable (a proxy page) | general text | `errors.unknown` |
| one field of a 422 | under its input, by the rule that failed | `errors.field.<tag>` (`required`, `min`, `max`, `email`, `oneof`, ...) |

- Keys that every project has, in every language: `errors.unknown`, `errors.http.` 400, 401, 403, 404, 409, 422, 429, 500 and 503, and `errors.field.` for each validate tag the backend uses. The body has the tag but not its limit, so write "too short or too small", not "at least 8"; the form checks the same rule first and shows the number.
- `coded`: under `common.errors` only 7-digit keys, one per business code (it ends in `01` to `99`), added in every language in the change that adds the code. `python3 <plugin-root>/tools/check-response.py <frontend repo> coded <backend repo>` checks it.
- `classic`: under `common.errors` only words. A general code such as `BAD_REQUEST` covers many rules: leave it untranslated, or the sentence that says which rule failed is lost.
- A word that Go did not send is the client's own: `UNAVAILABLE`, `UNAUTHENTICATED`, `INTERNAL`. Make it with `clientError(status, code)`.

## Tests to copy

```ts
// src/core/api/api-error.test.ts
import { expect, test } from 'vitest'
import { clientError, errorText, fieldText, toAppError } from './api-error'

const texts: Record<string, string> = {
  'common.errors.4090101': 'This e-mail is taken', 'common.errors.CONFLICT': 'Already exists',
  'errors.http.404': 'Not found', 'errors.http.500': 'Try again later', 'errors.http.503': 'No connection',
  'errors.unknown': 'Something went wrong', 'errors.field.required': 'Required',
}
const lookup = (k: string) => texts[k]
const show = (status: number, body: unknown) => errorText(toAppError(status, body), lookup)

test.each([
  ['classic, translated', 409, { code: 'CONFLICT', message: 'user with this email already exists' }, 'Already exists'],
  ['classic, sentence', 400, { code: 'BAD_REQUEST', message: 'insufficient stock' }, 'insufficient stock'],
  ['classic 500', 500, { code: 'INTERNAL_ERROR', message: 'internal server error' }, 'Try again later'],
  ['coded, translated', 409, { code: '4090101', message: 'USER_EMAIL_ALREADY_EXISTS', detail: 'x' }, 'This e-mail is taken'],
  ['coded standard', 404, { code: '4040100', message: 'USER_NOT_FOUND', detail: 'The user does not exist.' }, 'Not found'],
  ['coded, not translated', 400, { code: '4000301', message: 'SALE_INSUFFICIENT_STOCK', detail: 'Only 3 left.' }, 'Only 3 left. (4000301)'],
  ['coded without detail never shows the name', 400, { code: '4000301', message: 'SALE_INSUFFICIENT_STOCK' }, 'Something went wrong (4000301)'],
  ['coded 500', 500, { code: '5000000', message: 'INTERNAL_ERROR', detail: 'x' }, 'Try again later'],
  ['a proxy page', 502, '<html>bad gateway 10.0.0.5</html>', 'Something went wrong'],
  ['null body', 400, null, 'Something went wrong'],
])('%s', (_, status, body, want) => expect(show(status, body)).toBe(want))

test('client error', () => expect(errorText(clientError(503, 'UNAVAILABLE'), lookup)).toBe('No connection'))

test('fields', () => {
  const e = toAppError(422, { code: '4220100', errors: [{ field: 'email', tag: 'required', message: 'email is required' }, { field: 'age', tag: 'min', message: 'age must be at least 8' }, null] })
  expect(e.fields.map((f) => [f.field, fieldText(f, lookup)])).toEqual([['email', 'Required'], ['age', 'age must be at least 8']])
})
```
