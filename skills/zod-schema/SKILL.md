---
name: zod-schema
description: "Zod 4 syntax and semantics for any TypeScript project: read BEFORE writing or editing any schema or validation code (forms, URL search params, API responses, server-action inputs, env/config). Trigger even without the word 'Zod': 'add validation to this field', 'make this optional', 'the default value isn't applying', 'defaultValues won't typecheck', 'fix this validation error'. Also when a schema is copied from docs, migrated or AI-generated — assume Zod 3 syntax until checked. Covers .default() vs .prefault() vs .catch(), z.input vs z.output and the v3→v4 rename table. Syntax only; binding to a form, route or server action stays with tanstack-form, react-tanstack-router and nextjs-server-actions."
---

# Zod 4 — Schema Rules

Zod 4 is the current major (`zod@4`). The package root `"zod"` is v4; `"zod/v3"` exists only for legacy compat and should never appear in new code.

This skill exists because Zod 4 kept the v3 *spelling* of several APIs while changing their *meaning*. Code that looks correct, compiles in v3, and reads fine in review now behaves differently — most notably `.default()`. Silent behavior changes are far more expensive than syntax errors, so check semantics here before trusting a schema that "looks right."

> **Scope boundary.** This skill owns Zod itself. Where the schema file lives, how it reaches a form or a route, and how errors render are owned by the framework skills — see [Binding to the stack](#binding-to-the-stack).

---

## Core Invariants (always enforced)

- **`strict: true` in `tsconfig.json`.** Zod 4 relies on `strictNullChecks`, `strictFunctionTypes`, and `noImplicitThis`. Without them the inferred types are wrong in ways that surface as confusing errors elsewhere. TypeScript 5.5+.
- **Never use `.default()` on a schema that also has a `.transform()` or a mutating check** (`.trim()`, `.toLowerCase()`, `.toUpperCase()`) — the default skips them. Use `.prefault()`.
- **Never assume `z.infer` is the right type for form state.** It is `z.output`. Form state is usually `z.input`.
- **Never write v3 string formats** — `z.email()`, not `z.string().email()`. See the [rename table](#v3--v4-rename-table).
- **Never rely on `.default()` to handle `null`.** It only fires on `undefined`. A Go backend marshalling a nil pointer sends `null`, and the schema will throw.
- **One schema per contract, derived not retyped.** Build update/patch/filter schemas from the base with `.extend()` / `.partial()` / `.pick()` — never copy fields by hand.

---

## The `.default()` / `.prefault()` / `.catch()` decision

This is the single biggest source of Zod 4 bugs. All three supply a value when something is missing or wrong, but they fire at different points in the pipeline.

```
input ──► [ prefault: swaps in if undefined ] ──► validate + transform ──► [ default: swaps in if still undefined ] ──► output
                                                        │
                                                        └── fails ──► [ catch: swaps in ]
```

| Use | When it fires | Value must match | Reach for it when |
|---|---|---|---|
| `.prefault(v)` | input is `undefined`, **before** parsing | **input** type | the default should go through the schema's own cleaning/transform — this is Zod 3's old `.default()` behavior |
| `.default(v)` | input is `undefined`, **after** parsing, short-circuits | **output** type | the value is already in final form and needs no processing |
| `.catch(v)` | validation **failed** for any reason | **output** type | untrusted input that must never crash the page — URL params, `localStorage`, third-party JSON |

The behavioral difference in one example:

```ts
z.string().trim().toUpperCase().default(' tuna ')   // => ' tuna '   ❌ not trimmed, not uppercased
z.string().trim().toUpperCase().prefault(' tuna ')  // => 'TUNA'     ✅
```

And the type difference, which is what usually shows up first as a red squiggle:

```ts
z.string().transform(s => s.length).default('tuna')   // ❌ TS error — output is number
z.string().transform(s => s.length).prefault('tuna')  // ✅ 'tuna' is a valid input
```

**Rule of thumb:** a type error on `.default()` almost always means `.prefault()` was the intent. Don't "fix" it by casting the default or by loosening the schema — that hides a real behavioral difference.

### Nested object defaults

`.default({})` on an object requires the **full** output object, which forces every inner default to be written twice. `.prefault({})` lets the inner schemas supply their own:

```ts
const ThemeSchema = z.object({
  primary: z.string().default('#7C4DFF'),
  mode: z.enum(['light', 'dark']).default('light'),
})

const ConfigSchema = z.object({
  theme: ThemeSchema.prefault({}),   // ✅ inner defaults apply — nothing duplicated
  name: z.string(),
})

ConfigSchema.parse({ name: 'a' })
// => { name: 'a', theme: { primary: '#7C4DFF', mode: 'light' } }
```

### Handling `null` from an API

`.default()` and `.prefault()` both ignore `null`. When a backend can send `null` for a missing value — Go `*string`, MySQL `NULL`, an optional JSON field — say so explicitly:

```ts
notes: z.string().nullish().transform(v => v ?? ''),   // null | undefined → ''
count: z.number().nullable().catch(0),                 // also survives wrong types
```

### Dynamic defaults

Pass a function when the value must differ per parse — it is called each time, not captured once:

```ts
id: z.uuid().default(() => crypto.randomUUID()),
createdAt: z.date().default(() => new Date()),
```

---

## `z.input` vs `z.output`

Any coercion, transform, or default makes the two types diverge. Picking the wrong one is the usual cause of "my `defaultValues` won't typecheck."

```ts
const schema = z.object({
  name: z.string(),
  page: z.coerce.number().default(1),
  tags: z.array(z.string()).default([]),
})

type In  = z.input<typeof schema>   // { name: string; page?: unknown; tags?: string[] }
type Out = z.output<typeof schema>  // { name: string; page: number;   tags: string[] }
```

`z.infer` is an alias for `z.output`. Two consequences worth internalizing:

- **`z.coerce.*` widens its input to `unknown` in v4.** So `z.input` of a coerced field is useless for typing form state — this is the main reason to keep coercion out of form schemas.
- **`.default()` makes the field optional on the input side and required on the output side.** A `defaultValues` object typed as `z.infer` will demand values the form is about to supply anyway; typed as `z.input` it will allow `undefined` where the UI needs a controlled value.

### The pattern that avoids the whole problem

**Keep the form schema input-shaped: no `.default()`, no `.transform()`, no `z.coerce`.** Then input === output, `z.infer` is unambiguous, and `defaultValues` is a plain typed object. Do the shaping at the submit boundary instead:

```ts
// schemas/your-feature.schema.ts
export const getFeatureSchema = (t: Translator) =>
  z.object({
    title: z.string().min(1, t('feature.validation.titleRequired')),
    page: z.number().int().min(1),
    tags: z.array(z.string()),
  })

export type FeatureFormData = z.infer<ReturnType<typeof getFeatureSchema>>

// defaults are ordinary TypeScript — they cannot drift from the schema type
export const featureFormOptions = formOptions({
  defaultValues: { title: '', page: 1, tags: [] } satisfies FeatureFormData,
})
```

Reach for `z.input`/`z.output` explicitly only where a transform genuinely has to live inside the schema (FormData, URL params, an API response contract).

---

## v3 → v4 rename table

Everything on the left still runs but is deprecated; some of it prints warnings and all of it will be removed. Never write it in new code, and update it when touching a nearby line.

| Need | Write this | Not this |
|---|---|---|
| Email / URL / UUID | `z.email()`, `z.url()`, `z.uuid()` | `z.string().email()` etc. |
| ISO date / datetime | `z.iso.date()`, `z.iso.datetime({ offset: true })` | `z.string().datetime()` |
| Custom message | `{ error: 'msg' }` or `z.string().min(5, 'msg')` | `{ message: … }` |
| Required-field message | `z.string('validation.required')` — first arg is the type error | `required_error`, `invalid_type_error` |
| Enum (incl. TS enums) | `z.enum(E, 'msg')` | `z.nativeEnum(E)` |
| Strict / loose objects | `z.strictObject({…})`, `z.looseObject({…})` | `.strict()`, `.passthrough()` |
| Record | `z.record(z.string(), z.number())` — both args required | `z.record(z.number())` |
| Compose objects | `A.extend(B.shape)` or `A.safeExtend(B)` | `A.merge(B)` — **throws at runtime** if `A` has refinements |
| Boolean from a form/env string | `z.stringbool()` | `z.coerce.boolean()` — every non-empty string is `true`, including `'false'` |
| File upload | `z.file().max(1_000_000).mime(['image/png'])` | `z.instanceof(File)` + hand-rolled refinements |
| Read issues off an error | `err.issues` | `err.errors` |
| Format an error | `z.treeifyError(err)`, `z.flattenError(err)`, `z.prettifyError(err)` | `err.format()`, `err.flatten()` |
| Strip a wrapper | `.unwrap()` | `.removeDefault()` |
| Pre-parse default | `.prefault(v)` | `.default(v)` when a transform follows |
| Deep partial | build it explicitly | `.deepPartial()` — removed |

Two more things that changed without a rename:

- **Error-map precedence flipped.** If a project sets a custom error map both on the schema and at the `.parse()` call site, re-test which one wins — the v3 answer is no longer the v4 answer.
- **`.refine()` on an object must come last.** `.extend()`, `.partial()`, `.pick()`, and `.omit()` exist on the object type, not on the refined wrapper. Build the object, refine at the end.

---

## Binding to the stack

Read the owning skill for the wiring; this skill only settles what the schema itself should say.

| Context | Owning skill | The Zod-specific thing to get right |
|---|---|---|
| TanStack Form | `tanstack-form` | `formOptions.defaultValues` must match `z.input`. Prefer an input-shaped schema so it matches `z.infer` too. |
| TanStack Router search params | `react-tanstack-router`, `frontend-filter-pattern` | `schema.catch(v).default(v)`: `.catch()` handles garbage in the URL, `.default(v)` handles the param being absent. Both are needed; the `.default()` value is the **output** type. Not `fallback()` from `@tanstack/zod-adapter`: with Zod 4 it loses the inferred type. |
| Next.js Server Actions | `nextjs-server-actions` | `parsedInput` is `z.output`. What the client may send is `z.input`. Never take identity or role from `parsedInput`. |
| nuqs (Next.js client params) | `nextjs-nuqs` | nuqs parsers replace Zod for scalar params. Only use Zod inside `parseAsJson(schema)`. Don't maintain a parallel Zod schema for the same params. |
| React Hook Form | — | `useForm<z.input<S>, unknown, z.output<S>>(…)`. If the resolver reports a `Zod3Type` mismatch, upgrade `@hookform/resolvers`; never downgrade Zod. |

---

## Anti-patterns

| Don't | Why |
|---|---|
| `z.string().trim().default('x')` | The default skips `.trim()`. Use `.prefault()`. |
| `as any` / `as never` on a `.default()` value | Hides a real input/output mismatch that will resurface at runtime. |
| `z.coerce.number()` in a form schema | `z.input` becomes `unknown`, breaking `defaultValues` typing. Coerce at the boundary that actually receives strings (FormData, URL). |
| A second schema hand-written to mirror an existing one | They drift. Derive with `.extend()` / `.partial()` / `.pick()`. |
| `.catch()` on a create/update form field | It swallows the user's mistake instead of showing a message. `.catch()` is for untrusted non-user input. |
| Hardcoded English messages | Messages are translated — pass them in through the schema factory. See `frontend-i18n`. |

---

## Troubleshooting

For a specific compiler or runtime error, load **`references/troubleshooting.md`** — it maps the exact error text to the cause and the fix.
