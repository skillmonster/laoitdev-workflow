# Form Composition — Creating Shared Field Components

**Contents**
- Initial Setup (bootstrap once): form hook, contexts, App* exports
- Architecture: field wrapper layers
- Error Handling Pattern: touched state, helperText
- Creating a New Field Component: template for a field
- Creating a Form-Level Component: subscribe to form state
- AppSubmitButton — Loading State: isSubmitting, disabled rules
- TextFieldNumber — react-number-format: numeric input adapter
- Value Handling Reference: null, undefined, empty string

## Initial Setup (bootstrap once)

These two files must exist before any form can be built. Create them once when setting up the project — never recreate them in feature code.

### `createAppForm.tsx` — field and form contexts

```tsx
// src/shared/components/form/createAppForm.tsx
import { createFormHookContexts } from '@tanstack/react-form'

export const { fieldContext, formContext, useFieldContext, useFormContext } =
  createFormHookContexts()
```

- `useFieldContext` — used inside every **field** component (TextField, Select, etc.)
- `useFormContext` — used inside **form-level** components (SubmitButton, CancelButton)

### `hooks/useAppForm.ts` — registers all components, exports hooks

```ts
// src/shared/components/form/hooks/useAppForm.ts
import { createFormHook } from '@tanstack/react-form'
import { fieldContext, formContext } from '../createAppForm'
import { AppTextField } from '../components/AppTextField'
import { AppTextFieldNumber } from '../components/AppTextFieldNumber'
import { AppSelect } from '../components/AppSelect'
import { AppAutocomplete } from '../components/AppAutocomplete'
import { AppAutocompleteInfinite } from '../components/AppAutocompleteInfinite'
import { AppDatePicker } from '../components/AppDatePicker'
import { AppDateTimePicker } from '../components/AppDateTimePicker'
import { AppCheckbox } from '../components/AppCheckbox'
import { AppSwitch } from '../components/AppSwitch'
import { AppImageUploadField } from '../components/AppImageUploadField'
import { AppRichTextEditor } from '../components/AppRichTextEditor'
import { AppSubmitButton } from '../components/AppSubmitButton'

export const { useAppForm, withForm, withFieldGroup, useTypedAppFormContext } = createFormHook({
  fieldComponents: {
    TextField: AppTextField,
    TextFieldNumber: AppTextFieldNumber,
    Select: AppSelect,
    Autocomplete: AppAutocomplete,
    AutocompleteInfinite: AppAutocompleteInfinite,
    DatePicker: AppDatePicker,
    DateTimePicker: AppDateTimePicker,
    Checkbox: AppCheckbox,
    Switch: AppSwitch,
    ImageUploadField: AppImageUploadField,
    RichTextEditor: AppRichTextEditor,
  },
  formComponents: {
    SubmitButton: AppSubmitButton,
  },
  fieldContext,
  formContext,
})
```

### `index.ts` — public re-exports

```ts
// src/shared/components/form/index.ts
export { useAppForm, withForm, withFieldGroup, useTypedAppFormContext } from './hooks/useAppForm'
export { useFieldContext, useFormContext } from './createAppForm'
export { AppTextField } from './components/AppTextField'
export { AppTextFieldNumber } from './components/AppTextFieldNumber'
export { AppSelect } from './components/AppSelect'
export { AppAutocomplete } from './components/AppAutocomplete'
export { AppAutocompleteInfinite } from './components/AppAutocompleteInfinite'
export { AppDatePicker } from './components/AppDatePicker'
export { AppDateTimePicker } from './components/AppDateTimePicker'
export { AppCheckbox } from './components/AppCheckbox'
export { AppSwitch } from './components/AppSwitch'
export { AppImageUploadField } from './components/AppImageUploadField'
export { AppRichTextEditor } from './components/AppRichTextEditor'
export { AppSubmitButton } from './components/AppSubmitButton'
```

Feature code always imports from `@/shared/components/form` — never from individual component files.

---

## Architecture

```
src/shared/components/form/
├── createAppForm.tsx          ← fieldContext, formContext, useFieldContext, useFormContext
├── hooks/useAppForm.ts        ← createFormHook (registers all components)
├── index.ts                   ← public exports
└── components/
    ├── AppTextField.tsx             ← TextField
    ├── AppTextFieldNumber.tsx       ← TextFieldNumber (react-number-format)
    ├── AppSelect.tsx                ← Select (options array)
    ├── AppAutocomplete.tsx          ← Autocomplete (single/multi searchable)
    ├── AppAutocompleteInfinite.tsx  ← AutocompleteInfinite (paginated searchable)
    ├── AppDatePicker.tsx            ← DatePicker (Day.js, date only)
    ├── AppDateTimePicker.tsx        ← DateTimePicker (Day.js, date + time)
    ├── AppCheckbox.tsx              ← Checkbox (boolean)
    ├── AppSwitch.tsx                ← Switch (toggle)
    ├── AppImageUploadField.tsx      ← ImageUploadField (file + compression)
    ├── AppRichTextEditor.tsx        ← RichTextEditor (WYSIWYG)
    └── AppSubmitButton.tsx          ← SubmitButton (form-level, uses useFormContext)
```

> **Scaffolding from scratch:** All 12 files above must exist before any form can be built. The 4-step process below applies to every component — follow it for each one. None are optional: if a component is missing from `fieldComponents` in `useAppForm.ts`, calling `field.ComponentName` in any form will fail at runtime.

**Two context types — never mix them up:**
- `useFieldContext()` → for **field** components (TextField, Select, Autocomplete, etc.) — 11 components
- `useFormContext()` → for **form-level** components (SubmitButton, Cancel button) — registered under `formComponents`

---

## Error Handling Pattern

This is how every field component must handle validation errors. Get it wrong and errors silently won't show.

### TextField / TextFieldNumber pattern

```tsx
const field = useFieldContext()

const hasError = field.state.meta.isTouched && !field.state.meta.isValid
const errorMessage = hasError && field.state.meta.errors[0]?.message
  ? field.state.meta.errors[0].message
  : undefined

// In JSX:
<TextField
  error={hasError}
  helperText={errorMessage}
  ...
/>
```

**Why `isTouched &&` first?** Errors only appear after the user has interacted with the field — showing errors on untouched fields creates a bad initial UX where the whole form is red before the user has done anything.

### FormControl pattern (Select, custom pickers)

```tsx
const field = useFieldContext()

const hasError = field.state.meta.isTouched && !field.state.meta.isValid
const errorMessage = hasError && field.state.meta.errors[0]?.message
  ? field.state.meta.errors[0].message
  : undefined

// In JSX:
<FormControl fullWidth error={hasError}>
  <InputLabel id={`select-label-${field.name}`}>{label}</InputLabel>
  <Select
    labelId={`select-label-${field.name}`}
    value={...}
    onChange={...}
    onBlur={field.handleBlur}
  />
  {errorMessage && <FormHelperText>{errorMessage}</FormHelperText>}
</FormControl>
```

Note: `FormControl` receives the `error` prop — that's what colours the label and border. `FormHelperText` shows the message below.

### Autocomplete pattern

Pass error/helperText into `renderInput`'s TextField:

```tsx
renderInput={(params) => (
  <TextField
    {...params}
    label={label}
    error={field.state.meta.isTouched && !field.state.meta.isValid}
    helperText={
      field.state.meta.isTouched && !field.state.meta.isValid
        ? field.state.meta.errors[0]?.message
        : undefined
    }
  />
)}
```

---

## Creating a New Field Component

Follow all 4 steps — skipping any one causes the component to be unavailable in forms.

### Step 1 — Write the component in `components/`

```tsx
// src/shared/components/form/components/AppSwitch.tsx
import { FormControlLabel, Switch, type SwitchProps } from '@mui/material'
import { useFieldContext } from '../createAppForm'   // ← always from createAppForm

export interface AppSwitchProps extends Omit<SwitchProps, 'checked' | 'onChange' | 'onBlur'> {
  label: string
}

export function AppSwitch({ label, ...props }: AppSwitchProps) {
  const field = useFieldContext()    // ← useFieldContext for field components

  return (
    <FormControlLabel
      control={
        <Switch
          checked={Boolean(field.state.value)}
          onChange={(e) => field.handleChange(e.target.checked)}
          onBlur={field.handleBlur}
          {...props}
        />
      }
      label={label}
    />
  )
}
```

Rules for the component:
- Import `useFieldContext` from `'../createAppForm'`, never from `@tanstack/react-form`
- Never accept the field/form as a prop — get it from context
- Always wire `onBlur={field.handleBlur}` so touched state updates
- Use `field.handleChange(value)` — TanStack Form manages the value, not local state

### Step 2 — Register in `hooks/useAppForm.ts`

Add to `fieldComponents` (or `formComponents` for form-level components):

```ts
// src/shared/components/form/hooks/useAppForm.ts
import { AppSwitch } from '../components/AppSwitch'   // ← add import

// Complete registration — all 11 field components + 1 form component must be present
export const { useAppForm, withForm, withFieldGroup, useTypedAppFormContext } = createFormHook({
  fieldComponents: {
    TextField: AppTextField,
    TextFieldNumber: AppTextFieldNumber,
    Select: AppSelect,
    Autocomplete: AppAutocomplete,
    AutocompleteInfinite: AppAutocompleteInfinite,
    DatePicker: AppDatePicker,
    DateTimePicker: AppDateTimePicker,
    Checkbox: AppCheckbox,
    Switch: AppSwitch,             // ← add here
    ImageUploadField: AppImageUploadField,
    RichTextEditor: AppRichTextEditor,
  },
  formComponents: {
    SubmitButton: AppSubmitButton,
  },
  fieldContext,
  formContext,
})
```

### Step 3 — Export from `index.ts`

```ts
// src/shared/components/form/index.ts
export { AppSwitch } from './components/AppSwitch'   // ← add this line
```

### Step 4 — Use in any form

```tsx
<form.AppField name="isActive">
  {(field) => <field.Switch label={t('feature.isActive')} />}
</form.AppField>
```

---

## Creating a Form-Level Component

Form components (like SubmitButton) use `useFormContext` instead of `useFieldContext` and go in `formComponents`:

```tsx
// src/shared/components/form/components/AppCancelButton.tsx
import { Button } from '@mui/material'
import { useFormContext } from '../createAppForm'   // ← useFormContext for form components

export function AppCancelButton({ label, onCancel }: { label: string; onCancel: () => void }) {
  const form = useFormContext()

  return (
    <form.Subscribe selector={(state) => state.isDirty}>
      {(isDirty) => (
        <Button onClick={onCancel} disabled={!isDirty} variant="outlined">
          {label}
        </Button>
      )}
    </form.Subscribe>
  )
}
```

Register under `formComponents` in `useAppForm.ts`:

```ts
formComponents: {
  SubmitButton: AppSubmitButton,
  CancelButton: AppCancelButton,   // ← add here
},
```

Use as `<form.CancelButton label="Cancel" onCancel={...} />` (not inside `form.AppField`).

---

## AppSubmitButton — Loading State

`AppSubmitButton` uses `useFormContext` and subscribes to `isSubmitting`. Use MUI's native `loading` prop (v6.4+) — **never** manually wire `startIcon={<CircularProgress>}`.

### Implementation

```tsx
// src/shared/components/form/components/AppSubmitButton.tsx
import { Button, type ButtonProps } from '@mui/material'
import { useFormContext } from '../createAppForm'

export interface AppSubmitButtonProps extends Omit<ButtonProps, 'type' | 'loading'> {
  label: string
  isLoading?: boolean
}

export function AppSubmitButton({ label, isLoading, disabled, ...buttonProps }: AppSubmitButtonProps) {
  const form = useFormContext()

  return (
    <form.Subscribe selector={(state) => state.isSubmitting}>
      {(isSubmitting) => (
        <Button
          {...buttonProps}
          type="submit"
          variant={buttonProps.variant ?? 'contained'}
          loading={isLoading || isSubmitting}
          loadingPosition="start"
          disabled={disabled}
        >
          {label}
        </Button>
      )}
    </form.Subscribe>
  )
}
```

### Usage

```tsx
<form.SubmitButton label={t('common.save')} />

// With external mutation loading state
<form.SubmitButton label={t('common.save')} isLoading={mutation.isPending} />
```

### Key rules

- `loading` prop disables the button and shows `<CircularProgress color="inherit" size={16} />` automatically — no need to swap label text or conditionally render an icon.
- `loadingPosition="start"` places the spinner on the left so the label stays readable during submission.
- Pass `isLoading` from an external mutation when the async work happens outside TanStack Form's submit cycle (e.g., a follow-up API call after submission).
- Do **not** use `startIcon={isSubmitting ? <CircularProgress size={20} /> : null}` — that is the old pattern.

---

## TextFieldNumber — react-number-format

`AppTextFieldNumber` is **not** a plain `<input type="number">`. It uses `react-number-format`'s `NumericFormat` as the input component, wired via MUI's `slotProps.input.inputComponent`. This gives formatted display (thousand separators, prefix/suffix, decimal control) while the form field always stores a plain `number`.

### Usage

```tsx
<form.AppField name="price">
  {(field) => (
    <field.TextFieldNumber
      label={t('feature.price')}
      prefix="₭ "
      thousandSeparator
      decimalScale={2}
      min={0}
      required
    />
  )}
</form.AppField>

<form.AppField name="quantity">
  {(field) => (
    <field.TextFieldNumber
      label={t('feature.quantity')}
      decimalScale={0}
      allowNegative={false}
      min={1}
    />
  )}
</form.AppField>
```

### Props

| Prop | Type | Default | Description |
|---|---|---|---|
| `label` | `string` | required | Field label |
| `decimalScale` | `number` | `0` | Number of decimal places |
| `thousandSeparator` | `boolean \| string` | `false` | Adds `,` (or custom string) every 3 digits |
| `prefix` | `string` | — | Text shown before the number (e.g. `"$ "`) |
| `suffix` | `string` | — | Text shown after the number (e.g. `" kg"`) |
| `allowNegative` | `boolean` | `true` | Whether negative values are allowed |
| `allowLeadingZeros` | `boolean` | `false` | Whether `007` is kept as-is |
| `min` | `number` | — | Minimum value (enforced via `isAllowed`) |
| `required` | `boolean` | `false` | Appends `*` to label |

All other MUI `TextFieldProps` (except `value`, `onChange`, `onBlur`, `error`, `helperText`, `required`) are forwarded.

### Value handling

`NumericFormat` calls `onValueChange` with a `values` object. The internal adapter converts this to the standard `onChange({ target: { value: string } })` shape so it works with MUI TextField.

The field always stores a `number`. Empty input stores `0`:

```ts
const numValue = value === '' ? 0 : Number(value)
field.handleChange(numValue)
```

**Do not** use a plain `<TextField type="number">` or `<input type="number">` for numeric form fields — use `field.TextFieldNumber`. It handles formatting, min enforcement, and decimal precision consistently.

### Do not re-implement the adapter

If you need to add a new numeric field variant (e.g., percentage, currency with a different locale), create a new `App*` component that wraps `AppTextFieldNumber` or creates its own `NumericFormatCustom` with the same forwardRef + `onValueChange` pattern. Never bypass `react-number-format` for a field that needs formatting.

---

## Value Handling Reference

| Field type | `field.state.value` | `handleChange` call |
|---|---|---|
| Text | `string` | `field.handleChange(e.target.value)` |
| Number | `number` | Use `field.TextFieldNumber` — never raw `<input type="number">` |
| Boolean | `boolean` | `field.handleChange(e.target.checked)` |
| Single select (id) | `number \| null` | `field.handleChange(Number(value))` |
| Multi-select (ids) | `number[]` | `field.handleChange(values.map(getOptionValue))` |
| Date | `Dayjs \| null` | `field.handleChange(newValue)` |

**Number/string conversion in selects:** MUI Select always returns a string from `e.target.value`. Convert to number before calling `handleChange` when the field value is numeric:

```tsx
const numValue = Number(value)
field.handleChange(isNaN(numValue) ? value : numValue)
```

**Boolean in selects:** When a select field uses `"true"/"false"` string values, convert explicitly:

```tsx
if (value === 'true') field.handleChange(true)
else if (value === 'false') field.handleChange(false)
else field.handleChange(value)
```
