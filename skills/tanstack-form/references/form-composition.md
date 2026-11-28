# Form Composition — Full Reference

## Decision Guide

| Scenario | API | Gets | Type safety |
|---|---|---|---|
| Large form split into tab/accordion/step sections | `withForm` | `form` (full form) | Full — compile-time |
| Multi-step wizard — each step validates independently | `form.FormGroup` (see `form-groups.md`) | `group` (scoped sub-form) | Full — compile-time |
| Same field group reused across **multiple different forms** | `withFieldGroup` | `group` (subset of fields) | Full — compile-time |
| Child **cannot receive props** (inside `<Outlet />`) | `useFormContext` | `form` (untyped) | None |
| Child **cannot receive props** (NOT in `<Outlet />`) | `useTypedAppFormContext` | `form` (typed by opts) | Partial — no mismatch warning |

---

## `withForm` — split large forms into typed sections

Define at **module level** (outside any component). `defaultValues` is **type-only — not used at runtime** — it tells TypeScript what form shape to expect. Always pass `featureFormOptions.defaultValues` (from the schemas file) so the type stays in sync. Never inline a duplicate literal.

The render function must be a **named function** (`function Render`), not an arrow function — arrow functions cause ESLint hook rule errors.

```tsx
import { featureFormOptions } from '../../schemas/your-feature.schema'

export const FeatureInfoSection = withForm({
  defaultValues: featureFormOptions.defaultValues,  // type-only — references the schema object
  props: {} as { readonly: boolean },               // extra props alongside form
  render: function Render({ form, readonly }) {     // named function — required
    return (
      <form.AppForm>
        <form.AppField name="name">
          {(field) => <field.TextField label="Name" disabled={readonly} required />}
        </form.AppField>
        <form.AppField name="description">
          {(field) => <field.TextField label="Description" multiline rows={3} />}
        </form.AppField>
      </form.AppForm>
    )
  },
})
```

Parent usage:

```tsx
import { featureFormOptions, getFeatureSchema } from '../schemas/your-feature.schema'

function FeatureFormPage() {
  const schema = getFeatureSchema(t)
  const form = useAppForm({
    ...featureFormOptions,                // spreads defaultValues
    validators: { onChange: schema },
    onSubmit: async ({ value }) => await mutation.mutateAsync(value),
  })
  return (
    <form.AppForm>
      <Box component="form" onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }} noValidate>
        <FeatureInfoSection form={form} readonly={!canEdit} />
        <FeaturePricingSection form={form} />
        <form.SubmitButton label={t('common.save')} loading={mutation.isPending} />
      </Box>
    </form.AppForm>
  )
}
```

> Limit chaining `<form.AppForm>` to 3–5 levels — TypeScript performance degrades beyond that.

### `withForm` + `useSelector` inside the section

```tsx
export const PricingSection = withForm({
  defaultValues: featureFormOptions.defaultValues,
  render: function Render({ form }) {
    const couponType = useSelector(form.store, (s) => s.values.couponType)
    return (
      <form.AppForm>
        <form.AppField name="couponType">
          {(field) => <field.Select label="Coupon Type" options={COUPON_TYPE_OPTIONS} />}
        </form.AppField>
        {couponType === 'PERCENTAGE' && (
          <form.AppField name="discountPercent">
            {(field) => <field.TextFieldNumber label="Discount %" />}
          </form.AppField>
        )}
      </form.AppForm>
    )
  },
})
```

---

## `withFieldGroup` — reusable field group across multiple forms

Use `withFieldGroup` only when the **same set of fields appears in more than one unrelated form** (e.g. password fields on both Register and Change Password). For splitting a single large form, use `withForm` instead.

Key differences from `withForm`:
- Receives a **`group` object** (not `form`) — only has access to the fields declared in `defaultValues`
- To read parent form state, use `group.form.store` (e.g. `useSelector(group.form.store, ...)`)
- Does **not** accept validators — validate at the parent form's Zod schema level
- Requires a **`fields` prop** to map the group's local field names to the parent form's actual paths

`defaultValues` declares the shape of this group's fields — not the full form.

```tsx
// shared/components/form/groups/PasswordFieldGroup.tsx
import { withFieldGroup } from '@/shared/components/form'
import { useSelector } from '@tanstack/react-form'

export const PasswordFieldGroup = withFieldGroup({
  defaultValues: { password: '', confirm_password: '' },  // group's own field shape
  render: function Render({ group }) {                    // `group`, not `form`
    const password = useSelector(group.store, (s) => s.values.password)
    const isSubmitting = useSelector(group.form.store, (s) => s.isSubmitting)  // parent form state
    return (
      <>
        <group.AppField name="password">
          {(field) => <field.TextField label={t('auth.password')} type="password" required />}
        </group.AppField>
        <group.AppField name="confirm_password">
          {(field) => (
            <field.TextField
              label={t('auth.confirmPassword')}
              type="password"
              required
              error={!!password && field.state.value !== password}
            />
          )}
        </group.AppField>
      </>
    )
  },
})
```

Three ways to pass `fields`:

```tsx
{/* String prefix — maps group.password → form's "account.password" */}
<PasswordFieldGroup form={form} fields="account" />

{/* Explicit map — maps each field name to a top-level form path */}
<PasswordFieldGroup
  form={form}
  fields={{ password: 'password', confirm_password: 'confirm_password' }}
/>

{/* Array item — fields inside a list */}
<PasswordFieldGroup form={form} fields={`linked_accounts[${i}]`} />
```

---

## `useTypedAppFormContext` — typed context (last resort)

Use only when a child **cannot receive `form` as a prop at all** (e.g., deep inside a third-party layout that blocks props). Parent must wrap in `<form.AppForm>`.

Pass `{ ...featureFormOptions }` for type hints. TypeScript does **not warn** if the parent's form options don't match — mismatches cause silent runtime errors. Always prefer `withForm`.

```tsx
// Parent
function FeatureFormPage() {
  const form = useAppForm({ ...featureFormOptions, onSubmit: handleSubmit })
  return (
    <form.AppForm>
      <ThirdPartyLayout>
        <FeatureNameField />  {/* third-party layout; can't receive props */}
      </ThirdPartyLayout>
    </form.AppForm>
  )
}

// Child — types inferred from featureFormOptions, but no compile-time mismatch check
function FeatureNameField() {
  const form = useTypedAppFormContext({ ...featureFormOptions })
  return (
    <form.AppField name="name">
      {(field) => <field.TextField label={t('feature.name')} />}
    </form.AppField>
  )
}
```

> **Warning:** TypeScript will NOT catch a type mismatch between the parent's form and the options passed here. Use only when `withForm` is structurally impossible.

---

## `useFormContext` — untyped context (Outlet only)

The only situation where untyped context is acceptable — TanStack Router `<Outlet />` cannot receive props.

```tsx
// Parent route — wraps output in AppForm so context flows through Outlet
function ParentRoute() {
  const form = useAppForm({ defaultValues: { name: '' }, onSubmit: handleSubmit })
  return (
    <form.AppForm>
      <Outlet />
    </form.AppForm>
  )
}

// Child route — consumes untyped form from context
function ChildRoute() {
  const form = useFormContext()
  return (
    <form.AppField name="name">
      {(field) => <field.TextField label="Name" />}
    </form.AppField>
  )
}
```
