# Form Groups — Sub-Forms within a Parent Form

## What it is and when to use it

`form.FormGroup` turns a section of your form into a **sub-form** scoped to a specific field path. The group has its own validation lifecycle — you can validate and submit one step independently before advancing to the next.

Use `form.FormGroup` for **multi-step (wizard) forms** where each step should validate on its own before proceeding. It keeps all data in one parent form, so the final submission has the full value object without any merging.

**Do not confuse with `withFieldGroup`:**

| | `form.FormGroup` | `withFieldGroup` |
|---|---|---|
| Purpose | Sub-form with own validation + submit lifecycle | Reusable UI field group component |
| Renders fields with | `form.AppField` (full path, captured via closure) | `group.AppField` (path relative to group) |
| State | Own `group.state` (meta, isValid, isSubmitting) | No own state — writes directly to parent form |
| Validators | Accepts `validators` independently | No validators — validate at parent Zod schema |
| Use case | Multi-step forms, step-by-step validation | Same UI fields reused across multiple forms |

---

## How `group` and `form.AppField` work together

Inside `form.FormGroup`, the `children` callback receives a `group` object — but **`group` does not have `AppField`**. The `group` is only for validation state and submit control. Field rendering is done via `form.AppField` (captured from the parent via closure) with the full path prefixed by the group name:

```tsx
const form = useAppForm({
  defaultValues: {
    step1: { name: '', email: '' },
  },
})

<form.FormGroup name="step1" validators={...} onGroupSubmit={() => setStep(1)}>
  {(group) => (
    <>
      {/* ❌ Wrong — group.AppField does not exist */}
      {/* <group.AppField name="name"> */}

      {/* ✅ Correct — form.AppField with full path */}
      <form.AppField name="step1.name">
        {(field) => <field.TextField label="Name" required />}
      </form.AppField>

      {/* group is only used for state + handleSubmit */}
      <Button
        disabled={!group.state.meta.isValid}
        onClick={() => group.handleSubmit()}
      >
        Next
      </Button>
    </>
  )}
</form.FormGroup>
```

---

## `group` object — what it provides

| Property / Method | Description |
|---|---|
| `group.state.value` | Current values of this group's fields |
| `group.state.meta.isFieldsValid` | True when all fields pass field-level validation |
| `group.state.meta.isGroupValid` | True when group-level validators pass |
| `group.state.meta.isValid` | Combined — both fields and group validators pass |
| `group.state.meta.isSubmitting` | True during `group.handleSubmit()` |
| `group.handleSubmit()` | Validate this group only; calls `onGroupSubmit` on success |
| `group.insertFieldValue(name, val)` | Append to an array field within this group |
| `group.deleteField(name)` | Remove a field within this group |
| `group.store` | Raw store — use with `useSelector(group.store, ...)` for reactivity |

---

## Multi-Step Form Pattern

```tsx
// features/your-feature/components/YourFeatureWizard.tsx
import { useState } from 'react'
import { useSelector } from '@tanstack/react-form'
import { useAppForm } from '@/shared/components/form'

export function YourFeatureWizard() {
  const { t } = useTranslation()
  const [step, setStep] = useState(0)

  const form = useAppForm({
    defaultValues: {
      basic:   { name: '', email: '' },
      details: { company: '', role: '' },
    },
    onSubmit: async ({ value }) => {
      await mutation.mutateAsync(value)
    },
  })

  return (
    <form.AppForm>
      <Box component="form" onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }} noValidate>

        {/* Step 0 — validate only `basic` subtree */}
        {step === 0 && (
          <form.FormGroup
            name="basic"
            validators={{ onChange: getBasicSchema(t) }}
            onGroupSubmit={() => setStep(1)}
          >
            {(group) => (
              <>
                {/* form.AppField with full path — `form` captured via closure */}
                <form.AppField name="basic.name">
                  {(field) => <field.TextField label={t('feature.name')} required />}
                </form.AppField>
                <form.AppField name="basic.email">
                  {(field) => <field.TextField label={t('feature.email')} required />}
                </form.AppField>

                <Button
                  variant="contained"
                  disabled={!group.state.meta.isValid}
                  onClick={() => group.handleSubmit()}
                >
                  {t('common.next')}
                </Button>
              </>
            )}
          </form.FormGroup>
        )}

        {/* Step 1 — validate only `details` subtree */}
        {step === 1 && (
          <form.FormGroup
            name="details"
            validators={{ onChange: getDetailsSchema(t) }}
            onGroupSubmit={() => setStep(2)}
          >
            {(group) => (
              <>
                <form.AppField name="details.company">
                  {(field) => <field.TextField label={t('feature.company')} required />}
                </form.AppField>
                <form.AppField name="details.role">
                  {(field) => <field.TextField label={t('feature.role')} required />}
                </form.AppField>

                <Stack direction="row" spacing={1}>
                  <Button variant="outlined" onClick={() => setStep(0)}>{t('common.back')}</Button>
                  <Button
                    variant="contained"
                    disabled={!group.state.meta.isValid}
                    onClick={() => group.handleSubmit()}
                  >
                    {t('common.next')}
                  </Button>
                </Stack>
              </>
            )}
          </form.FormGroup>
        )}

        {/* Step 2 — review + final submit of full form */}
        {step === 2 && (
          <>
            {/* Read completed step values for a summary */}
            {/* form.getFieldValue('basic'), form.getFieldValue('details') */}
            <Stack direction="row" spacing={1}>
              <Button variant="outlined" onClick={() => setStep(1)}>{t('common.back')}</Button>
              <form.SubmitButton label={t('common.submit')} loading={mutation.isPending} />
            </Stack>
          </>
        )}

      </Box>
    </form.AppForm>
  )
}
```

---

## Validation Schemas per Step

Define a Zod schema factory per step — each `FormGroup` validates its own slice:

```ts
// features/your-feature/schemas/your-feature.schema.ts
export const getBasicSchema = (t: TFunction) =>
  z.object({
    name:  z.string().min(2, t('feature.validation.nameMin')),
    email: z.email(t('feature.validation.emailInvalid')),
  })

export const getDetailsSchema = (t: TFunction) =>
  z.object({
    company: z.string().min(1, t('feature.validation.companyRequired')),
    role:    z.string().min(1, t('feature.validation.roleRequired')),
  })

// Full form defaultValues still lives in formOptions
export const featureFormOptions = formOptions({
  defaultValues: {
    basic:   { name: '', email: '' },
    details: { company: '', role: '' },
  },
})
```

---

## `useSelector` inside a FormGroup

To react to group validation state inside the group (e.g. conditionally show an error banner), use `useSelector(group.store, ...)`:

```tsx
{(group) => {
  const isValid = useSelector(group.store, (s) => s.meta.isValid)
  return (
    <>
      <form.AppField name="basic.name">
        {(field) => <field.TextField label="Name" required />}
      </form.AppField>
      {!isValid && group.state.meta.submissionAttempts > 0 && (
        <Alert severity="error">{t('common.fixErrors')}</Alert>
      )}
      <Button onClick={() => group.handleSubmit()}>Next</Button>
    </>
  )
}}
```

---

## Dynamic / Async Validation

```tsx
<form.FormGroup
  name="basic"
  validators={{
    onChangeAsync: async ({ value }) => {
      const exists = await checkEmailExists(value.email)
      return exists ? t('feature.validation.emailTaken') : undefined
    },
  }}
>
  {(group) => (...)}
</form.FormGroup>
```

---

## FormGroup Props Reference

| Prop | Purpose |
|---|---|
| `name` | Path into the parent form's values (e.g. `"basic"`, `"details"`) |
| `validators` | Validators for this group's subtree — accepts Zod schemas or custom functions |
| `onGroupSubmit` | Called when `group.handleSubmit()` passes validation |
| `onGroupSubmitInvalid` | Called when `group.handleSubmit()` fails validation |
| `children` | Render function receiving the `group` object |
