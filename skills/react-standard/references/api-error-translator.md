# `useAPIErrorTranslator` Reference

**Import:** `import { useAPIErrorTranslator } from '@/shared/hooks'`  
**Source:** `src/shared/hooks/useAPIErrorTranslator.ts`

---

## Returned functions

| Function | Returns | Use for |
|---|---|---|
| `translateError(error)` | `string` | Standard mutation `onError` — single translated message |
| `getTranslatedErrorWithDetail(error)` | `{ message, detail? }` | When you need a headline message + separate validation detail lines |
| `translateField(fieldName)` | `string` | Translate a field name via `fields.*` i18n key |
| `translateValidationError(message)` | `string` | Translate a single validation error string by regex pattern |
| `translateBusinessError(status, message)` | `string` | Translate by API status code (`INVALID_ARGUMENT`, `NOT_FOUND`, etc.) |

---

## Standard usage — mutation `onError`

```tsx
import { useAPIErrorTranslator } from '@/shared/hooks'

const { showSuccess, showError } = useSnackbar()
const { translateError } = useAPIErrorTranslator()

mutation.mutate(data, {
  onSuccess: () => showSuccess(t('feature.createSuccess')),
  onError: (error) => showError(translateError(error)),
})
```

---

## `translateError` — resolution priority

1. Axios error + API validation details array → first detail line translated via `apiValidation.*`
2. Axios error + API status code → business error via `errors.{category}.*`
3. Network error → `errors.http.503`
4. Timeout error → `errors.http.504`
5. Generic `Error` → `error.message`
6. Fallback → `"An unexpected error occurred"`

---

## `getTranslatedErrorWithDetail` — when to use

Use when the API may return multiple validation detail lines you want to render separately from the headline message:

```tsx
const { getTranslatedErrorWithDetail } = useAPIErrorTranslator()

mutation.mutate(data, {
  onError: (error) => {
    const { message, detail } = getTranslatedErrorWithDetail(error)
    showError(detail ? `${message}\n${detail}` : message)
  },
})
```

`detail` is a newline-joined string of all translated validation detail messages. It is `undefined` when the error has no details array.

---

## `apiValidation.*` — server-side field validation errors

When the API returns validation details, `translateValidationError` maps the message pattern to a translation key:

| Key | Parameters | Pattern matched |
|---|---|---|
| `apiValidation.required` | `{ field }` | `{field} is required` |
| `apiValidation.min` | `{ field, n }` | `{field} must be at least {n} characters` |
| `apiValidation.max` | `{ field, n }` | `{field} must be at most {n} characters` |
| `apiValidation.email` | `{ field }` | `{field} must be a valid email address` |
| `apiValidation.phoneE164` | — | Lao phone format error |
| `apiValidation.gt` | `{ field, n }` | `{field} must be greater than {n}` |
| `apiValidation.gte` | `{ field, n }` | `{field} must be at least {n}` |
| `apiValidation.oneof` | `{ field, options }` | `{field} must be one of: {options}` |

Field names come from `fields.{fieldName}` in the translation files.

---

## `translateBusinessError` — status codes handled

| Status | Behavior |
|---|---|
| `INVALID_ARGUMENT` | Entity + message pattern lookup in `entityErrorMap`, then `generalErrors` |
| `NOT_FOUND` | `errors.http.404` |
| `ALREADY_EXISTS` | Entity lookup, fallback to `errors.http.409` |
| `UNAUTHENTICATED` | `errors.unauthenticated.*` |
| `UNAUTHORIZED` | `errors.unauthorized.authenticationRequired` |
| `PERMISSION_DENIED` | `errors.permissionDenied.generic` |
| `INTERNAL` | `errors.internal.serverError` |
| `UNAVAILABLE` | `errors.unavailable.*` |

---

## Adding a new business error

When the backend returns a new error code, update two places:

### 1. Add to `useAPIErrorTranslator.ts`

Find the matching entity in `entityErrorMap` (or `generalErrors`) inside `translateBusinessError` and add the entry:

```ts
['event', [
  // existing entries...
  { match: 'invalid status', key: 'errors.invalidArgument.invalidEventStatus' },  // add here
]],
```

### 2. Add translation keys to both locale files

`src/assets/locales/en/translation.json`:
```json
"errors": {
  "invalidArgument": {
    "invalidEventStatus": "Invalid event status"
  }
}
```

`src/assets/locales/lo/translation.json`:
```json
"errors": {
  "invalidArgument": {
    "invalidEventStatus": "ສະຖານະເຫດການບໍ່ຖືກຕ້ອງ"
  }
}
```

Always add keys to **both** files at the same time.
