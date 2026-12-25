# Errors the server found

The form checks the same rules first, so a 422 is rare: a rule only the server has, or a client that is out of date. When it comes, put each text under its input and never throw one away.

```ts
// src/shared/components/form/server-errors.ts
import type { AnyFormApi } from '@tanstack/react-form'

/**
 * Shows each text under its input until the user edits that field.
 * Returns the texts whose field is not in this form: show them in the toast.
 */
export function setServerErrors(form: AnyFormApi, errors: Record<string, string[] | undefined>): string[] {
  const rest: string[] = []
  for (const [name, texts] of Object.entries(errors)) {
    if (!texts?.length) continue
    // instance: the input is on the screen. An error on a field nobody sees would block the form in silence.
    if (!form.fieldInfo[name]?.instance) { rest.push(...texts); continue }
    form.setFieldMeta(name, (meta) => ({
      ...meta,
      isTouched: true,                                              // App* fields show errors only after touch
      errorMap: { ...meta.errorMap, onSubmit: [{ message: texts.join(', ') }] },   // the shape of a Zod issue
    }))
  }
  return rest
}
```

- Next.js: `setServerErrors(form, result.validationErrors.fieldErrors)`; the action has translated the texts already (`nextjs-server-actions` → `references/hooks-and-forms.md`).
- Start: `setServerErrors(form, texts)`, with `texts` built from `error.fields` (`start-server-functions` → `references/crud.md`).
- `field` in the answer is the JSON name (`product_id`, `items[0].name`). When the form uses another name, map it before the call.
- Only field errors. A business error (duplicate e-mail, not enough stock) goes to the toast by its code, unless the screen spec puts it under a field.
