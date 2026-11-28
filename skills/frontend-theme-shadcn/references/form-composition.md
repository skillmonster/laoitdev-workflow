# Form Composition — shadcn `App*` Field Components (TanStack Form)

This is the **shadcn implementation** of the shared `App*` field components. The TanStack Form logic — `useAppForm`, `withForm`, `form.FormGroup`, reactivity — is owned by the **`tanstack-form`** skill and is identical here. Only the rendering differs: these components wrap shadcn primitives (`Input`, `Select`, `Switch`, `Popover`+`Calendar`, …) instead of MUI.

> **Do not use shadcn's `<Form>` / `<FormField>` components.** Those are wrappers around **react-hook-form**, which this project does not use. Wire TanStack Form's field context directly to the raw shadcn primitives (`@/components/ui/input`, etc.) as shown below.

The registered names match `frontend-theme-mui` exactly (`TextField`, `Select`, `Autocomplete`, `DatePicker`, `Checkbox`, `Switch`, `SubmitButton`, …) so any feature code written against `tanstack-form` renders unchanged whether the project is on MUI or shadcn.

---

**Contents**
- Initial Setup (bootstrap once): form hook, contexts, App* exports
- The shadcn Error-Handling Pattern: aria-invalid, error text under field
- Field Component Examples: text, select, checkbox, date
- Form-Level Component — AppSubmitButton: isSubmitting, disabled rules
- Adding a New Field Component (4 steps): template for a field
- Value Handling Reference: null, undefined, empty string

## Initial Setup (bootstrap once)

Create these once when setting up the project — never in feature code.

### `createAppForm.tsx` — field and form contexts

```tsx
// src/shared/components/form/createAppForm.tsx
import { createFormHookContexts } from '@tanstack/react-form'

export const { fieldContext, formContext, useFieldContext, useFormContext } =
  createFormHookContexts()
```

- `useFieldContext` — inside every **field** component (TextField, Select, …)
- `useFormContext` — inside **form-level** components (SubmitButton, CancelButton)

### `hooks/useAppForm.ts` — registers all components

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
// …one line per component (same list as the registration above)
```

Feature code always imports from `@/shared/components/form` — never from individual files. The registration and export lists are the same 11 field + 1 form component as the MUI theme; keep the names identical so form code is portable.

---

## The shadcn Error-Handling Pattern

shadcn primitives have **no `error`/`helperText` props** (that's MUI). Show validation state with:
1. `aria-invalid={hasError}` on the control, plus `border-destructive` via `cn()`.
2. A `<p className="text-sm text-destructive">` message below the field.

Wrap each field in a small label+control+error stack. A tiny `FieldShell` helper keeps every component consistent:

```tsx
// src/shared/components/form/components/FieldShell.tsx
import { Label } from '@/components/ui/label'
import { cn } from '@/lib/utils'

export function FieldShell({
  name, label, required, error, children, className,
}: {
  name: string; label?: string; required?: boolean
  error?: string; children: React.ReactNode; className?: string
}) {
  return (
    <div className={cn('flex flex-col gap-1.5', className)}>
      {label && (
        <Label htmlFor={name}>
          {label}{required && <span className="text-destructive"> *</span>}
        </Label>
      )}
      {children}
      {error && <p className="text-sm text-destructive">{error}</p>}
    </div>
  )
}
```

Derive `hasError`/`error` the same way in every field (errors only show after touch):

```tsx
const field = useFieldContext<string>()
const hasError = field.state.meta.isTouched && !field.state.meta.isValid
const error = hasError ? field.state.meta.errors[0]?.message : undefined
```

**Why `isTouched &&` first?** Untouched fields shouldn't render red on first paint.

---

## Field Component Examples

### AppTextField

```tsx
// src/shared/components/form/components/AppTextField.tsx
import { Input } from '@/components/ui/input'
import { Textarea } from '@/components/ui/textarea'
import { cn } from '@/lib/utils'
import { useFieldContext } from '../createAppForm'
import { FieldShell } from './FieldShell'

export interface AppTextFieldProps {
  label?: string
  required?: boolean
  multiline?: boolean
  type?: string
  placeholder?: string
  disabled?: boolean
}

export function AppTextField({ label, required, multiline, ...props }: AppTextFieldProps) {
  const field = useFieldContext<string>()
  const hasError = field.state.meta.isTouched && !field.state.meta.isValid
  const error = hasError ? field.state.meta.errors[0]?.message : undefined
  const Control = multiline ? Textarea : Input

  return (
    <FieldShell name={field.name} label={label} required={required} error={error}>
      <Control
        id={field.name}
        value={field.state.value ?? ''}
        onChange={(e) => field.handleChange(e.target.value)}
        onBlur={field.handleBlur}
        aria-invalid={hasError}
        className={cn(hasError && 'border-destructive focus-visible:ring-destructive')}
        {...props}
      />
    </FieldShell>
  )
}
```

Rules for every field component:
- Import `useFieldContext` from `'../createAppForm'`, never from `@tanstack/react-form`.
- Never accept `field`/`form` as a prop — read it from context.
- Always wire `onBlur={field.handleBlur}` so touched state updates.
- Call `field.handleChange(value)` — TanStack Form owns the value, no local state.

### AppSelect

```tsx
import { Select, SelectContent, SelectItem, SelectTrigger, SelectValue } from '@/components/ui/select'
import { useFieldContext } from '../createAppForm'
import { FieldShell } from './FieldShell'

interface Option { value: string; label: string }

export function AppSelect({ label, required, options, placeholder }: {
  label?: string; required?: boolean; options: Option[]; placeholder?: string
}) {
  const field = useFieldContext<string>()
  const hasError = field.state.meta.isTouched && !field.state.meta.isValid
  const error = hasError ? field.state.meta.errors[0]?.message : undefined

  return (
    <FieldShell name={field.name} label={label} required={required} error={error}>
      <Select
        value={field.state.value ?? ''}
        onValueChange={(v) => field.handleChange(v)}
      >
        <SelectTrigger id={field.name} aria-invalid={hasError}
          className={hasError ? 'border-destructive' : undefined}>
          <SelectValue placeholder={placeholder} />
        </SelectTrigger>
        <SelectContent>
          {options.map((o) => <SelectItem key={o.value} value={o.value}>{o.label}</SelectItem>)}
        </SelectContent>
      </Select>
    </FieldShell>
  )
}
```

> On Radix projects `Select` values are **always strings** (on Base UI, read the project's `components/ui/select.tsx` first — `references/base-ui.md`). If the form field is numeric, store option values as strings and `Number(...)`-convert in `onValueChange` before `handleChange` — mirror the MUI value-handling table below.

### AppSwitch / AppCheckbox

```tsx
import { Switch } from '@/components/ui/switch'
import { Label } from '@/components/ui/label'
import { useFieldContext } from '../createAppForm'

export function AppSwitch({ label }: { label: string }) {
  const field = useFieldContext<boolean>()
  return (
    <div className="flex items-center gap-2">
      <Switch
        id={field.name}
        checked={Boolean(field.state.value)}
        onCheckedChange={(checked) => field.handleChange(checked)}
      />
      <Label htmlFor={field.name}>{label}</Label>
    </div>
  )
}
```

`AppCheckbox` is identical using `@/components/ui/checkbox` with `onCheckedChange`.

### AppDatePicker / AppDateTimePicker

shadcn has no date-picker component — compose `Popover` + `Calendar` (react-day-picker, installed by `bunx shadcn@latest add calendar popover`). Store the value as a `Date | null` (or Day.js, matching the project's date lib):

```tsx
import { format } from 'date-fns'
import { Calendar } from '@/components/ui/calendar'
import { Popover, PopoverContent, PopoverTrigger } from '@/components/ui/popover'
import { Button } from '@/components/ui/button'
import { CalendarIcon } from 'lucide-react'
import { useFieldContext } from '../createAppForm'
import { FieldShell } from './FieldShell'

export function AppDatePicker({ label, required }: { label?: string; required?: boolean }) {
  const field = useFieldContext<Date | null>()
  const hasError = field.state.meta.isTouched && !field.state.meta.isValid
  const error = hasError ? field.state.meta.errors[0]?.message : undefined
  const value = field.state.value ?? undefined

  return (
    <FieldShell name={field.name} label={label} required={required} error={error}>
      <Popover>
        <PopoverTrigger asChild>
          <Button variant="outline" onBlur={field.handleBlur}
            className={hasError ? 'border-destructive justify-start' : 'justify-start'}>
            <CalendarIcon className="mr-2 h-4 w-4" />
            {value ? format(value, 'PP') : <span className="text-muted-foreground">Pick a date</span>}
          </Button>
        </PopoverTrigger>
        <PopoverContent className="w-auto p-0">
          <Calendar mode="single" selected={value} onSelect={(d) => field.handleChange(d ?? null)} />
        </PopoverContent>
      </Popover>
    </FieldShell>
  )
}
```

### AppTextFieldNumber

Same contract as MUI's — the field stores a plain `number`, display is formatted. Use `react-number-format`'s `NumericFormat` with shadcn's `Input` as the `customInput`:

```tsx
import { NumericFormat } from 'react-number-format'
import { Input } from '@/components/ui/input'
import { useFieldContext } from '../createAppForm'
import { FieldShell } from './FieldShell'

export function AppTextFieldNumber({ label, required, prefix, suffix, thousandSeparator, decimalScale = 0, allowNegative = false, min }: {
  label?: string; required?: boolean; prefix?: string; suffix?: string
  thousandSeparator?: boolean | string; decimalScale?: number; allowNegative?: boolean; min?: number
}) {
  const field = useFieldContext<number>()
  const hasError = field.state.meta.isTouched && !field.state.meta.isValid
  const error = hasError ? field.state.meta.errors[0]?.message : undefined

  return (
    <FieldShell name={field.name} label={label} required={required} error={error}>
      <NumericFormat
        id={field.name}
        customInput={Input}
        value={field.state.value ?? 0}
        prefix={prefix} suffix={suffix}
        thousandSeparator={thousandSeparator}
        decimalScale={decimalScale} allowNegative={allowNegative}
        onValueChange={(v) => field.handleChange(v.floatValue ?? 0)}
        onBlur={field.handleBlur}
        isAllowed={(v) => min === undefined || v.floatValue === undefined || v.floatValue >= min}
        aria-invalid={hasError}
      />
    </FieldShell>
  )
}
```

Never use `<input type="number">` for a formatted numeric field — always `field.TextFieldNumber`.

---

## Form-Level Component — AppSubmitButton

Uses `useFormContext` and subscribes to `isSubmitting`. shadcn's `Button` has no `loading` prop — render a `lucide-react` spinner conditionally:

```tsx
// src/shared/components/form/components/AppSubmitButton.tsx
import { Button, type ButtonProps } from '@/components/ui/button'
import { Loader2 } from 'lucide-react'
import { useFormContext } from '../createAppForm'

export interface AppSubmitButtonProps extends Omit<ButtonProps, 'type'> {
  label: string
  isLoading?: boolean
}

export function AppSubmitButton({ label, isLoading, disabled, ...props }: AppSubmitButtonProps) {
  const form = useFormContext()
  return (
    <form.Subscribe selector={(s) => s.isSubmitting}>
      {(isSubmitting) => {
        const loading = isLoading || isSubmitting
        return (
          <Button type="submit" disabled={disabled || loading} {...props}>
            {loading && <Loader2 className="mr-2 h-4 w-4 animate-spin" />}
            {label}
          </Button>
        )
      }}
    </form.Subscribe>
  )
}
```

Register under `formComponents`; use as `<form.SubmitButton label={t('common.save')} isLoading={mutation.isPending} />`.

---

## Adding a New Field Component (4 steps)

Same procedure as MUI — skipping any step makes the component unavailable at runtime:

1. **Write** it in `components/`, reading `useFieldContext` from `'../createAppForm'`, wiring `onBlur`/`handleChange`, and rendering errors via `FieldShell`.
2. **Register** it in `hooks/useAppForm.ts` under `fieldComponents` (or `formComponents`).
3. **Export** it from `index.ts`.
4. **Use** it: `<form.AppField name="…">{(field) => <field.YourComponent … />}</form.AppField>`.

---

## Value Handling Reference

| Field type | `field.state.value` | `handleChange` call |
|---|---|---|
| Text | `string` | `field.handleChange(e.target.value)` |
| Number | `number` | Use `field.TextFieldNumber` — never raw number input |
| Boolean | `boolean` | `field.handleChange(checked)` (`onCheckedChange`) |
| Single select (string) | `string` | `field.handleChange(v)` |
| Single select (id) | `number \| null` | `field.handleChange(Number(v))` — Radix Select emits strings (check Base UI) |
| Multi-select (ids) | `number[]` | `field.handleChange(values.map(Number))` |
| Date | `Date \| null` | `field.handleChange(d ?? null)` |

On Radix, `Select` always emits a **string** — convert to number before `handleChange` when the field is numeric. On Base UI check what the project's `Select` emits before copying this.
