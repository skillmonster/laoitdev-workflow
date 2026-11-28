# Focus Management

TanStack Form fires `onSubmitInvalid` when the form fails validation on submit. Use the project's utility (`src/shared/utils/focusFirstInvalidField.ts`; when the project has none yet, create it there as the reuse scan says) instead of rolling your own per form.

## Import

```tsx
import { focusFirstInvalidField } from '@/shared/utils/focusFirstInvalidField'
```

## `onSubmitInvalid` (standard)

Requires a `ref` on the `<form>` element. Read the ref inside the callback, as below: a helper that takes `() => formRef.current` and is called during render (`createOnSubmitInvalidFocusHandler(() => formRef.current)`) fails the `react-hooks/refs` rule of `eslint-plugin-react-hooks` 7 ("Passing a ref to a function may read its value during render"; checked against 7.1.1).

```tsx
export function FeatureForm() {
  const formRef = useRef<HTMLFormElement>(null)

  const form = useAppForm({
    defaultValues: { name: '', amount: 0 },
    validators: { onChange: schema },
    onSubmitInvalid: () => focusFirstInvalidField(formRef.current),
    onSubmit: async ({ value }) => { /* ... */ },
  })

  return (
    <form.AppForm>
      <Box
        component="form"
        ref={formRef}
        onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }}
        noValidate
      >
        {/* fields */}
        <form.SubmitButton label={t('common.save')} loading={mutation.isPending} />
      </Box>
    </form.AppForm>
  )
}
```

Options:
```tsx
onSubmitInvalid: () => focusFirstInvalidField(formRef.current, {
  scroll: true,          // default: true
  behavior: 'smooth',   // default: 'smooth'
}),
```

## `focusFirstInvalidField` (imperative)

The same call after server errors or when re-validating from a stepper:

```tsx
requestAnimationFrame(() => {
  focusFirstInvalidField(formRef.current)               // returns true if found
  focusFirstInvalidField(formRef.current, { scroll: false })
})
```

## How it works

Two-pass DOM query inside the form element:

1. `[aria-invalid="true"]` — scrolls the closest field wrapper into view, then focuses
2. A fallback selector matching the UI library's own error-state class — when `aria-invalid` isn't set

`requestAnimationFrame` defers the query until after React flushes error state into the DOM.

> This project's UI library is MUI, so the actual selectors are `.MuiFormControl-root` (field wrapper) and `.Mui-error` (error state) — see `frontend-theme-mui` if you need the concrete class names. If the UI library ever changes, only these selectors inside `focusFirstInvalidField` need updating; the two-pass query strategy itself doesn't.

## `noValidate` is required

Always set `noValidate` on the `<form>` element — without it the browser's native validation fires first and can block `onSubmitInvalid` from running.

```tsx
<Box component="form" ref={formRef} onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }} noValidate>
```
