# Zod Schemas for Server Actions

The schema is the contract between the form and the action — and, because an action is a public endpoint, it is the **only** thing standing between the outside world and the service layer. This file covers Zod 4 syntax, the patterns that matter for actions specifically, and how translated messages fit.

Zod 4 is the current major (`bun add zod`). Standard Schema support (Zod ≥ 3.24) is what lets next-safe-action accept it with no adapter.

## Contents

1. [One schema, two callers](#1-one-schema-two-callers)
2. [Zod 4 syntax cheat sheet](#2-zod-4-syntax-cheat-sheet)
3. [Input type vs output type](#3-input-type-vs-output-type)
4. [FormData schemas](#4-formdata-schemas)
5. [Deriving update/filter schemas](#5-deriving-updatefilter-schemas)
6. [Translated messages from the server](#6-translated-messages-from-the-server)
7. [Cross-field rules and business rules](#7-cross-field-rules-and-business-rules)

---

## 1. One schema, two callers

```ts
// features/your-feature/schemas/your-feature.schema.ts
import { z } from 'zod'

/** Structural type — satisfied by next-intl's `useTranslations()` and `getTranslations()`. */
export type Translator = (key: string, values?: Record<string, unknown>) => string

export const getCreateYourFeatureSchema = (t: Translator) =>
  z.object({
    name: z.string().min(1, t('validation.required')).max(255, t('validation.maxLength', { max: 255 })),
    email: z.email(t('validation.email')),
    phone: z.string().regex(/^\+856\d{8,10}$/, t('validation.phoneE164')).optional().or(z.literal('')),
    status: z.enum(['active', 'inactive'], t('validation.required')),
    quota: z.number().min(0, t('validation.positive')),
    startDate: z.iso.date(t('validation.date')).optional(),
  })

export const getUpdateYourFeatureSchema = (t: Translator) =>
  getCreateYourFeatureSchema(t).extend({ id: z.number() })

export type CreateYourFeatureInput = z.infer<ReturnType<typeof getCreateYourFeatureSchema>>
export type UpdateYourFeatureInput = z.infer<ReturnType<typeof getUpdateYourFeatureSchema>>
```

The factory shape comes from `frontend-i18n`. What's new on Next.js is that it has **two callers**, on opposite sides of the server boundary:

| Caller | Gets its translator from | Purpose |
|---|---|---|
| Form component (client) | `useTranslations()` | translated messages under each field — the usual path |
| Action (server) | `await getTranslations()` inside an async `inputSchema` factory | the security boundary; still fully translated |

```ts
// in the action
.inputSchema(async () => getCreateYourFeatureSchema(await getTranslations()))
```

Because `next-intl`'s server API is awaitable and `.inputSchema()` accepts an async factory, the two sides run the **same rules** with the **same messages** — no identity-translator trick, no untranslated fallback path. The factory re-runs per call, so it always reflects the current request's locale rather than whatever was loaded at import time.

Declaring the parameter as a structural `Translator` type rather than importing next-intl's own type keeps the schema file free of framework imports, so the same file compiles if the app ever moves.

---

## 2. Zod 4 syntax cheat sheet

What changed from Zod 3, and what to write now:

| Need | Zod 4 | Avoid |
|---|---|---|
| Email / URL / UUID | `z.email()`, `z.url()`, `z.uuid()` | `z.string().email()` (deprecated) |
| ISO date / datetime | `z.iso.date()`, `z.iso.datetime({ offset: true })` | `z.string().datetime()` |
| Custom message | `z.string().min(5, 'msg')` or `{ error: 'msg' }` | `{ message: … }`, `required_error`, `invalid_type_error` |
| Required-field message | `z.string('validation.required')` (first arg = type error) | `required_error` |
| Enum | `z.enum(['a', 'b'], 'msg')` | `z.nativeEnum()` (absorbed into `z.enum`) |
| Strict / loose objects | `z.strictObject({…})`, `z.looseObject({…})` | `.strict()`, `.passthrough()` (still work, deprecated) |
| Record | `z.record(z.string(), z.number())` — both args required | `z.record(z.number())` |
| Numeric string from a form | `z.coerce.number()` | manual `parseInt` in the action |
| Boolean from a form | `z.stringbool()` | `z.coerce.boolean()` — any non-empty string becomes `true`, including `"false"` |
| File | `z.file().max(1_000_000).mime(['image/png', 'image/jpeg'])` | `z.instanceof(File)` + hand-rolled refinements |
| Error inspection | `z.treeifyError(err)`, `z.flattenError(err)`, `z.prettifyError(err)` | `err.format()`, `err.flatten()` |

Everything else — `.optional()`, `.nullable()`, `.default()`, `.refine()`, `.transform()`, `.extend()`, `.pick()`, `.omit()`, `.partial()`, `z.infer` — is unchanged.

`z.object()` **strips** unknown keys by default. That's the behavior you want for actions: extra fields a caller injects never reach the service.

---

## 3. Input type vs output type

Every coercion or transform makes the schema's input and output types differ, and that difference is exactly the client/server split:

```ts
const schema = z.object({ quota: z.coerce.number() })

type Sent     = z.input<typeof schema>   // { quota: unknown }  — what the client may send
type Received = z.output<typeof schema>  // { quota: number }   — what parsedInput is
```

`z.infer` is an alias for `z.output`. Type form state and default values from `z.input` when the form holds raw strings; type the service payload from `z.output`. Getting these backwards produces a form whose `defaultValues` won't typecheck against a coerced number field.

---

## 4. FormData schemas

`<form action={…}>` and `execute(new FormData(e.currentTarget))` deliver `FormData`, where **every field is a string** (or a `File`). Two options:

**`zod-form-data`** (`bun add zod-form-data`) — handles the extraction and repeatable fields:

```ts
import { zfd } from 'zod-form-data'

const schema = zfd.formData({
  name: zfd.text(z.string().min(1, 'validation.required')),
  quota: zfd.numeric(z.number().min(0)),
  active: zfd.checkbox(),
  tags: zfd.repeatable(),
  file: zfd.file(z.file().max(1_000_000)),
})
```

**Plain Zod with coercion**, when the form is simple:

```ts
const schema = z.object({
  name: z.string().min(1, 'validation.required'),
  quota: z.coerce.number().min(0),
  active: z.stringbool().default(false),
})
```

Either way, remember the missing-checkbox trap: an unchecked box sends **nothing**, so the field must be `.optional()` or `.default(false)` — otherwise every submission fails with "required".

---

## 5. Deriving update/filter schemas

Build derived schemas from the base one rather than retyping fields — a field added to create then automatically exists in update:

```ts
export const getUpdateYourFeatureSchema = (t: Translator) =>
  getCreateYourFeatureSchema(t).extend({ id: z.number() })

// Partial update (PATCH semantics)
export const getPatchYourFeatureSchema = (t: Translator) =>
  getCreateYourFeatureSchema(t).partial().extend({ id: z.number() })

// Delete: only the id
export const deleteYourFeatureSchema = z.object({ id: z.number() })
```

`deleteYourFeatureSchema` needs no `t` — it produces no user-facing message, so a plain constant is honest. Don't add a factory wrapper for schemas with no translatable content.

For **search/filter params** (URL state read by a Server Component's `searchParams`), keep using a plain schema with `.catch()` fallbacks so a hand-edited URL can't crash the page:

```ts
export const yourFeatureSearchSchema = z.object({
  page: z.coerce.number().catch(1),
  page_size: z.coerce.number().catch(20),
  search: z.string().optional(),
})
```

That is the App Router replacement for TanStack Router's `fallback()` + `validateSearch` (see `nextjs-standard` → Routing).

---

## 6. The async schema factory

`.inputSchema()` accepts an **async function** instead of a schema, and that one capability is what lets the server produce translated messages. It runs on every call, so it always reflects the current request's locale:

```ts
import { getTranslations } from 'next-intl/server'

const inputSchema = async () => getCreateYourFeatureSchema(await getTranslations())

export const createYourFeature = authAction
  .metadata({ actionName: 'createYourFeature' })
  .inputSchema(inputSchema)
  .action(async ({ parsedInput, ctx }) => { /* … */ })
```

Three consequences to plan for:

- **`returnValidationErrors` needs the same schema for type inference. Pass the factory function itself**, not its result: `returnValidationErrors(inputSchema, { … })`. Binding the factory to a named const, as above, makes that natural.
- The async form also receives the **previous schema** (`async (prevSchema) => prevSchema.extend({…})`), which is how you build a base client that all CRUD actions extend — see next-safe-action's "Extend schemas".
- Awaiting a translator per call is cheap (messages are already loaded for the request), so there's no reason to cache it or fall back to untranslated messages.

Namespaces, ICU message syntax, and where `getTranslations` may be used: **`frontend-i18n`** → `references/next-intl.md`.

---

## 7. Cross-field rules and business rules

**Cross-field rules the client can check** belong in the schema, so both sides enforce them:

```ts
getCreateYourFeatureSchema(t).refine((v) => v.endDate >= v.startDate, {
  error: t('validation.endDateAfterStart'),
  path: ['endDate'],          // attaches the error to the field, not the form
})
```

Note `.refine()` on an object schema must come **after** `.extend()`/`.partial()` — those methods exist on the object type, not on the refined wrapper. Build the object first, refine last.

**Rules that need the database or API** (uniqueness, quota remaining, state transitions) cannot live in a schema. Check them in the action and report them through the validation channel so they render next to the field:

```ts
const existing = await yourFeatureService.findByEmail(parsedInput.email, ctx.token)
if (existing) {
  return returnValidationErrors(schema, { email: { _errors: ['yourFeature.validation.emailTaken'] } })
}
```

Author these in the **formatted** shape (`{ field: { _errors: [...] } }`) regardless of the client's configured shape — the conversion to `flattened` happens afterwards. Use `_errors` at the root for form-level messages ("registration is closed").
