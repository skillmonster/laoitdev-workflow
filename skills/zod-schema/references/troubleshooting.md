# Zod 4 — Error Lookup

Find the error text, apply the fix. Every entry here is a Zod 4 behavior change or a v3 habit, not a generic TypeScript problem.

## Contents

1. [Compile-time errors](#1-compile-time-errors)
2. [Runtime surprises](#2-runtime-surprises)
3. [Library integration errors](#3-library-integration-errors)
4. [Migration sweep](#4-migration-sweep)

---

## 1. Compile-time errors

### `Type 'string' is not assignable to type 'number'` — pointing at a `.default()` argument

The schema has a `.transform()` after the type the default was written for, so the default is being checked against the **output** type.

```ts
z.string().transform(s => s.length).default('tuna')   // ❌
z.string().transform(s => s.length).prefault('tuna')  // ✅
```

The same error with a mutating check (`.trim()`, `.toLowerCase()`) usually compiles fine but is silently wrong — see [runtime surprises](#2-runtime-surprises).

### `Argument of type '{}' is not assignable to parameter of type '{ a: string; b: number }'` — on an object `.default({})`

`.default()` on an object wants the complete output object. Switch to `.prefault({})` and let the inner defaults fill it:

```ts
z.object({ a: z.string().default('x'), b: z.number().default(1) }).prefault({})
```

### `Property 'x' is optional in type 'A' but required in type 'B'` — on `defaultValues`

`z.infer` was used where `z.input` was needed, or vice versa. A `.default()` makes a field optional on the input side and required on the output side.

Preferred fix: remove `.default()` from the form schema and put the value in `defaultValues` instead, so input and output match. If the default must stay in the schema, type the form explicitly:

```ts
useForm<z.input<typeof schema>, unknown, z.output<typeof schema>>({ … })
```

### `Type 'unknown' is not assignable to type 'number'`

A `z.coerce.*` field is being read through `z.input`. In Zod 4 the input side of a coerced field is `unknown` by design. Keep coercion out of form schemas; coerce only where strings genuinely arrive (FormData, URL params, env vars).

### `Property 'errors' does not exist on type 'ZodError'`

`err.errors` → `err.issues`.

### `Property 'format' / 'flatten' does not exist`

`err.format()` → `z.treeifyError(err)`, `err.flatten()` → `z.flattenError(err)`. For a human-readable string use `z.prettifyError(err)`.

### `Expected 2 arguments, but got 1` — on `z.record(...)`

Both key and value schemas are required: `z.record(z.string(), z.number())`.

### `Property 'extend' does not exist on type 'ZodEffects' / refined schema`

`.refine()` was called before `.extend()` / `.partial()` / `.pick()`. Those methods live on the object type. Build the object first, refine last.

### `Object literal may only specify known properties, and 'message' does not exist`

`{ message: '…' }` → `{ error: '…' }`. Same for `required_error` and `invalid_type_error`, which are both replaced by `error`.

### Types resolve as `any` or inference collapses across the whole file

`strict` is off in `tsconfig.json`. Zod 4 requires it. Minimum viable set if full strict isn't possible yet:

```json
{ "compilerOptions": { "strictNullChecks": true, "strictFunctionTypes": true } }
```

---

## 2. Runtime surprises

### The default value isn't trimmed / lowercased / transformed

`.default()` short-circuits — the value is returned as-is without going through the schema. Use `.prefault()`.

```ts
z.string().trim().toUpperCase().default(' tuna ')   // => ' tuna '
z.string().trim().toUpperCase().prefault(' tuna ')  // => 'TUNA'
```

This one compiles cleanly, so it only shows up as a data bug. Grep for `.default(` on any schema that also has `.trim()`, `.toLowerCase()`, `.toUpperCase()`, or `.transform()`.

### `ZodError: expected string, received null` on a field that has a default

`.default()` and `.prefault()` fire on `undefined` only. `null` is a value, and it fails validation.

Common source: a Go backend marshalling a nil pointer, or a MySQL `NULL`. Handle it explicitly:

```ts
z.string().nullish().transform(v => v ?? '')   // null | undefined → ''
z.number().nullable().catch(0)                 // also survives a wrong type
```

### A boolean field is `true` when the value was `'false'`

`z.coerce.boolean()` is `Boolean(value)` — every non-empty string is truthy. Use `z.stringbool()`, which understands `'true'/'false'`, `'1'/'0'`, `'yes'/'no'`, `'on'/'off'`.

### `A.merge(B)` throws

Zod 4 refuses to merge when the receiving schema carries refinements, because the resulting refinement semantics were ambiguous in v3. Use `.extend(B.shape)` or `.safeExtend(B)`, and apply refinements after composing.

### An unchecked checkbox fails validation as "required"

An unchecked box submits nothing at all, so the field arrives as `undefined`. Mark it `.optional()` or give it `.default(false)`.

### Custom error messages changed which one wins

Error-map precedence flipped between v3 and v4. If a project sets a map both on the schema and at the `.parse()` call site, re-test the output rather than assuming the v3 result carries over.

### Defaults inside a tuple behave differently than before

Zod 4 fills tuple positions that have defaults, keeps absent trailing optionals absent, and preserves an explicitly passed `undefined`. If tuple parsing looks different after an upgrade, this is why — the current behavior is the intended one.

---

## 3. Library integration errors

### `Type 'ZodObject' is not assignable to type 'Zod3Type'` (or similar) from a resolver

`@hookform/resolvers` is too old. Upgrade the resolver package — never pin Zod back to v3 to satisfy it. React Hook Form v8 with `@hookform/resolvers` v4+ is the clean combination.

### A form library rejects the schema entirely

Check whether it wants a Standard Schema. Zod 4 implements it, so most modern libraries (TanStack Form, next-safe-action, tRPC v11+) accept a Zod schema directly with no adapter. If a project still imports an adapter package for one of these, it's leftover from v3.

### A search param is wrong, missing, or its type is lost

`.catch()` handles an **invalid** value; it does not supply a value when the param is **absent**. Both are needed:

```ts
page: z.number().catch(1).default(1)
```

`fallback()` from `@tanstack/zod-adapter` does the same catch at run time, but with Zod 4 the object loses its inferred type (`{[x: string]: any}`), so do not use it.

The `.default(1)` value is checked against the output type — which is `number` here, so it type-checks. If a transform is ever added to that field, this becomes `.prefault()`.

---

## 4. Migration sweep

When upgrading a codebase or reviewing AI-generated schemas, sweep in this order — mechanical renames first, behavioral traps last with tests around them.

```bash
# 1. v3 string formats
rg "z\.string\(\)\.(email|url|uuid|cuid|cuid2|ulid|emoji|ip|base64|nanoid|datetime|date|time|duration)\("

# 2. v3 error-message options
rg "required_error|invalid_type_error|\{\s*message:"

# 3. deprecated object/enum/record APIs
rg "nativeEnum|\.strict\(\)|\.passthrough\(\)|deepPartial|removeDefault|\.merge\("

# 4. error inspection
rg "\.errors\b|\.format\(\)|\.flatten\(\)"

# 5. the behavioral trap — review every hit by hand
rg -B2 "\.default\(" | rg -A2 "trim|toLowerCase|toUpperCase|transform"
```

Steps 1–4 are safe to apply in bulk. Step 5 is not: each hit needs a judgment call about whether the default was meant to be processed (`.prefault()`) or was already final (`.default()`).

### Why generated schemas keep coming back v3-flavoured

Zod 3 was the standard for years, so training data and most blog posts still show `z.string().email()`. Assistants reproduce it by default. Two mitigations, both worth having:

- Keep a line in the project rules (`.cursorrules`, `CLAUDE.md`, or equivalent): *"Use Zod v4: `z.email()`, not `z.string().email()`; `{ error: … }`, not `{ message: … }`."* One example is enough to shift the pattern.
- Run sweep steps 1–4 as a lint pass before merging any AI-authored schema file.
