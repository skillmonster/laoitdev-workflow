---
name: tanstack-form
description: "How to build forms using TanStack Form v1 (TanStack Start, Next.js or React+Vite) with the shared useAppForm hook and App* field components. Use this whenever creating or modifying any form — create forms, update/edit forms, filter forms, or modal forms. Also use this the first time a project builds a form at all: it covers bootstrapping the createFormHookContexts/createFormHook infrastructure from scratch, not just using it once it exists. Covers step-by-step form setup, every field component, useSelector/form.Subscribe reactivity (useStore is deprecated), withForm/withFieldGroup/useTypedAppFormContext/form.FormGroup composition, Zod schema, field listeners, nested/array fields, and submit patterns."
---

# TanStack Form — Step-by-Step

> **Which stack?** Run `frontend-standard` detection if unsure.
> - **TanStack Start:** read this file. Only the `onSubmit` call and the `TFunction` import differ (Start submits through a server function).
> - **React SPA (Vite, existing projects):** read this file; the Vite `onSubmit` is the default shown here (this skill has no `references/react-spa-vite.md`, nothing is Vite-only).
> - **Next.js:** follow the existing Next.js notes in this file.

The project uses TanStack Form v1 with a shared `useAppForm` hook that pre-binds all field and form components. Always use this instead of raw `useForm`.

> This skill is **UI-neutral** — it owns the TanStack Form patterns (`useAppForm`, `withForm`, `form.FormGroup`, reactivity, etc.), which stay identical across UI libraries. JSX examples below use MUI tags (`Box`, `Button`, `Stack`, `Typography`) for concreteness, but those belong to the matched theme skill. Detect it via `frontend-standard`: on MUI read `frontend-theme-mui`, on shadcn read `frontend-theme-shadcn` — each provides the same-named `App*` field components (`field.TextField`, `field.Select`, …), so the form code here is written once and renders in whichever library the project uses.

## Core Rules

- Always use `useAppForm`, never raw `useForm`
- Wrap every form: `<form.AppForm>` → `<form>` (or `<Box component="form">`) → fields
- Submit via `form.handleSubmit()` — always call `e.preventDefault()` first
- Use `<form.SubmitButton>` rather than a raw `<Button type="submit">`
- **Never pass `form: any` as a prop** — use `withForm` to split sections instead
- **Reset the form only after a successful submit** (`form.reset()` when the call succeeded). On an API error keep the values and show the error; clearing them makes the user retype everything *(found in a Start dry run; see `start-server-functions` → `references/crud.md`)*.
- **What `onSubmit` calls is framework-specific:** on Vite, `await mutation.mutateAsync(value)`; on Start, the same call, where `mutation` is a `useMutation` whose `mutationFn` calls the server function through `useServerFn` (`save({ data: value })`; without Query, `await save({ data: value })` in `onSubmit`; see `start-server-functions`); on Next.js, `await executeAsync(value)` from `useAction` — read **`nextjs-server-actions`** for the full submit/error-mapping pattern

---

## File Locations

Form-related files map to the feature folder defined in `feature-architecture`:

| What | File path |
|---|---|
| Form component | `features/your-feature/components/YourFeatureForm.tsx` |
| Schema + `formOptions` | `features/your-feature/schemas/your-feature.schema.ts` |
| `YourFeatureFormApi` type alias | `features/your-feature/types/index.ts` |
| `withForm` section components | `features/your-feature/components/YourFeatureFormSections/BasicInfoSection.tsx` |

**Never** put schema or `formOptions` inside the component file — the schema lives in `schemas/`, the component in `components/`. `withForm` section components always go under `YourFeatureFormSections/` inside `components/`.

---

## 1. Infrastructure Setup

All hooks and field components live in `src/shared/components/form/` and are re-exported from its `index.ts`. Import from there — never from individual component files.

### First form in this project?

Check whether `src/shared/components/form/index.ts` exists. **Exists** → it is wired, reuse it; never recreate the `createFormHook` call in feature code. **Missing** → read `references/bootstrap.md` first, then continue here.

Once bootstrapped (or if it already exists), import from the barrel file:

```ts
// Import hooks
import { useAppForm, withForm, withFieldGroup, useTypedAppFormContext, useFormContext } from '@/shared/components/form'

// Import field components directly only when needed outside a form context
import { AppTextField, AppSelect, AppAutocomplete } from '@/shared/components/form'
```

The 11 registered field components (`TextField`, `TextFieldNumber`, `Select`, `Autocomplete`, `AutocompleteInfinite`, `DatePicker`, `DateTimePicker`, `Checkbox`, `Switch`, `ImageUploadField`, `RichTextEditor`) and 1 form component (`SubmitButton`) are the target set for MUI projects — shadcn projects may register fewer until more are needed. Once registered, never recreate the `createFormHook` call.

---

## 2. Basic Form Setup

`defaultValues` always come from `featureFormOptions` in `schemas/` — never defined inline in the component. This keeps the type shared with `withForm` sections.

```tsx
// features/your-feature/components/YourFeatureForm.tsx
import { featureFormOptions, getFeatureSchema } from '../schemas/your-feature.schema'

export function FeatureForm() {
  const { t } = useTranslation()
  const formRef = useRef<HTMLFormElement>(null)
  const schema = getFeatureSchema(t)

  const form = useAppForm({
    ...featureFormOptions,              // spread — never pick only defaultValues
    validators: { onChange: schema },
    onSubmitInvalid: () => focusFirstInvalidField(formRef.current), // reads the ref only when the form fires; see references/focus-management.md
    onSubmit: async ({ value }) => {
      await mutation.mutateAsync(value)
    },
  })

  return (
    <form.AppForm>
      <Box
        component="form"
        ref={formRef}
        onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }}
        noValidate
      >
        <form.AppField name="name">
          {(field) => <field.TextField label={t('feature.name')} required />}
        </form.AppField>

        <form.AppField name="count">
          {(field) => <field.TextFieldNumber label={t('feature.count')} />}
        </form.AppField>

        <form.SubmitButton label={t('common.save')} loading={mutation.isPending} />
      </Box>
    </form.AppForm>
  )
}
```

> `noValidate` is required — without it the browser's native validation fires before TanStack Form's `onSubmitInvalid`.

---

## 3. Field Components

All accessed via `field.ComponentName` inside `<form.AppField name="...">`.

| Component | Use for |
|---|---|
| `field.TextField` | Text input, multiline, inline select (with `select` + `<MenuItem>`) |
| `field.TextFieldNumber` | Numeric input — uses `react-number-format` (`bun add react-number-format`) |
| `field.Select` | Dropdown with `options: { value, label }[]` array |
| `field.Autocomplete` | Searchable dropdown (single or multi) |
| `field.AutocompleteInfinite` | Paginated searchable dropdown |
| `field.DatePicker` | Date only (Day.js) |
| `field.DateTimePicker` | Date + time (Day.js) |
| `field.Checkbox` | Boolean checkbox |
| `field.Switch` | Toggle switch |
| `field.ImageUploadField` | File upload with compression |
| `field.RichTextEditor` | WYSIWYG text editor |

**TextFieldNumber key props:** `thousandSeparator`, `prefix`, `suffix`, `decimalScale` (default `0`), `allowNegative` (default `false`), `min`

Load `references/field-components.md` for full usage examples of every component.

---

## 4. Nested Fields & Array Fields

```tsx
{/* Nested object — dot notation */}
<form.AppField name="name.en">
  {(field) => <field.TextField label={t('feature.nameEn')} required />}
</form.AppField>

{/* Array item — bracket notation */}
<form.AppField name={`items[${index}].title`}>
  {(field) => <field.TextField label={t('feature.itemTitle')} required />}
</form.AppField>
```

Imperatively manage arrays inside event handlers:

```tsx
const items = form.getFieldValue('items') ?? []
form.setFieldValue('items', [...items, newItem])              // add
form.setFieldValue('items', items.filter((_, i) => i !== idx)) // remove
```

---

## 5. Field Listeners

Run side-effects when a field value changes (auto-format, cascade resets):

```tsx
<form.AppField
  name="slug"
  listeners={{
    onChange: ({ value }) => {
      const sanitized = sanitizeSlugInput(String(value ?? ''))
      if (sanitized !== value) form.setFieldValue('slug', sanitized)
    },
  }}
>
  {(field) => <field.TextField label={t('feature.slug')} />}
</form.AppField>
```

---

## 6. Reactivity

TanStack Form does **not** re-render automatically on value changes. Opt in explicitly.

| Need | Use |
|---|---|
| Value in `useEffect`, hooks, or component body logic | `useSelector(form.store, selector)` |
| Value only used inside JSX, want isolated re-render | `form.Subscribe` |
| "Unsaved changes" (a navigation blocker, a disabled Save) | `s.isDefaultValue` (false once values differ from the defaults); never `isDirty`, which stays true after the user types the initial value back |

```tsx
import { useSelector } from '@tanstack/react-form'

// Component body — conditional render, cascade reset
const couponType = useSelector(form.store, (s) => s.values.couponType)

// JSX — isolated re-render
<form.Subscribe selector={(s) => s.isSubmitting}>
  {(isSubmitting) => <Button disabled={isSubmitting}>Save</Button>}
</form.Subscribe>
```

**Always pass a selector to `useSelector`** — without it every form state change re-renders the whole component. (`useStore` is the same API under its old, deprecated name — replace it wherever you see it.)

Load `references/reactivity.md` for cascade reset pattern and full examples.

---

## 7. Form Composition

Three APIs serve different composition scenarios — choose based on **why** you can't just pass `form` as a prop:

| Scenario | API | Gets | Type safety |
|---|---|---|---|
| Large form split into tab/accordion/step sections | `withForm` | `form` (full form) | Full — compile-time |
| Multi-step wizard — each step validates independently | `form.FormGroup` | `group` (scoped sub-form) | Full — compile-time |
| Same field group reused across **multiple different forms** | `withFieldGroup` | `group` (subset of fields) | Full — compile-time |
| Child **cannot receive props** (inside `<Outlet />`) | `useFormContext` | `form` (untyped) | None |
| Child **cannot receive props** (NOT in `<Outlet />`) | `useTypedAppFormContext` | `form` (typed by opts) | Partial — no mismatch warning |

**Short rule:** use `withForm` by default when splitting a form. Only reach for `withFieldGroup` when the exact same fields appear in more than one unrelated form. Use `form.FormGroup` for multi-step/wizard forms where each step validates independently. Avoid the context APIs unless props genuinely can't flow.

Before writing any of them, load `references/form-composition.md`: the code of all four APIs (module-level definition, `defaultValues` as type-only input from `featureFormOptions`, the named `function Render`, `group` vs `group.form` stores, the `fields` prop mapping, the context fallbacks), and `references/form-groups.md` for the multi-step wizard pattern, per-step Zod schemas and the `group` object API.

---

## 8. Schema & formOptions

Both live in `features/your-feature/schemas/your-feature.schema.ts`.

```ts
import { z } from 'zod'
import type { TFunction } from 'i18next'   // Vite and Start (react-i18next); on Next.js see the note below
import { formOptions } from '@tanstack/react-form'

// Zod schema — factory so translated error messages are generated at runtime
export const getFeatureSchema = (t: TFunction) => z.object({
  name: z.string().min(1, t('feature.validation.nameRequired')).max(255),
  count: z.number().min(0),
  category_id: z.number().min(1, t('feature.validation.categoryRequired')),
  status: z.string().min(1, t('feature.validation.statusRequired')),
  notes: z.string().nullable(),
})

export type FeatureFormData = z.infer<ReturnType<typeof getFeatureSchema>>

// NOTE (Next.js): the library is next-intl, not i18next. Type the parameter structurally —
//   type Translator = (key: string, values?: Record<string, unknown>) => string
// so the same factory serves the form (`useTranslations()`) and the Server Action
// (`await getTranslations()`). See `frontend-i18n` and `nextjs-server-actions`.

// formOptions — single source of truth for defaultValues, shared by useAppForm AND withForm
export const featureFormOptions = formOptions({
  defaultValues: {
    name: '',
    count: 0,
    category_id: null as number | null,   // Select with number options, optional → null
    status: '' as string,                  // Select with string options, required → ''
    notes: null as string | null,
  },
})
```

### defaultValues type must match option value type

When a field uses `field.Select` or `field.Autocomplete`, the `defaultValues` type must exactly match the `value` type of the options — otherwise runtime type errors or silent mismatches occur:

| Field scenario | Options value type | Correct defaultValue |
|---|---|---|
| Required Select (string options) | `string` | `'' as string` |
| Optional Select (string options) | `string` | `null as string \| null` |
| Required Select (number options) | `number` | `0 as number` or first option id |
| Optional Select (number options) | `number` | `null as number \| null` |
| Multi-select | `string[]` | `[] as string[]` |
| Checkbox / Switch | `boolean` | `false` |
| Nullable text | `string \| null` | `null as string \| null` |

```ts
// OPTIONS defined in constants/your-feature.constants.ts (string values)
export const STATUS_OPTIONS = [
  { value: 'active', label: 'yourFeature.status.active' },
  { value: 'inactive', label: 'yourFeature.status.inactive' },
] as const

// defaultValues in schemas/your-feature.schema.ts
export const featureFormOptions = formOptions({
  defaultValues: {
    status: '' as string,               // ✅ matches string option values
    category_id: null as number | null, // ✅ matches number option values, optional
  },
})
```

```ts
// ❌ Wrong — type mismatch with string options
defaultValues: { status: null as string | null }  // if Zod expects z.string().min(1)
defaultValues: { status: 0 }                      // number default for string options

// ✅ Correct
defaultValues: { status: '' as string }           // required string Select
defaultValues: { status: null as string | null }  // optional string Select + z.string().nullable()
```

---

## 9. Submit Patterns

### With confirmation dialog
```tsx
const form = useAppForm({
  onSubmit: async ({ value }) => {
    const confirmed = await confirm({ title: t('feature.confirmUpdate'), confirmText: t('common.save') })
    if (!confirmed) return
    mutation.mutate(value, {
      onSuccess: () => { showSuccess(t('feature.updateSuccess')); navigate({ to: '..' }) },
      onError: (error) => showError(translateError(error)),
    })
  },
})
```

### Sticky footer submit bar
The container markup (sticky positioning, spacing, cancel/submit row) is a page-layout pattern owned by `frontend-theme-mui` — see its `references/page-patterns.md` → "Sticky Footer Submit Bar". Slot `form.SubmitButton` into that pattern in place of a generic submit button.

---

## References

- `references/field-components.md` — full usage examples for every field component
- `references/reactivity.md` — useSelector cascade reset, form.Subscribe patterns
- `references/form-composition.md` — withFieldGroup, useTypedAppFormContext, useFormContext, extended withForm
- `references/form-groups.md` — form.FormGroup, multi-step wizard pattern, per-step Zod schemas, group object API
- `references/focus-management.md` — focusFirstInvalidField and the lint-safe `onSubmitInvalid` shape
- For filter forms synced with URL — see `frontend-filter-pattern` skill
