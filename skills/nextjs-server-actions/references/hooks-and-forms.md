# Executing Actions — Hooks & Forms

How an action gets from a click to a result. Pick the execution API from the table in SKILL.md, then find its section here.

## Contents

1. [`useAction` — the default](#1-useaction--the-default)
2. [TanStack Form + `executeAsync`](#2-tanstack-form--executeasync)
3. [Delete with a confirm dialog](#3-delete-with-a-confirm-dialog)
4. [`useStateAction` — `<form action={…}>` with callbacks](#4-usestateaction--form-actionformaction)
5. [`useActionState` — forms that work without JS](#5-useactionstate--forms-that-work-without-js)
6. [`useOptimisticAction` — instant feedback](#6-useoptimisticaction--instant-feedback)
7. [File uploads](#7-file-uploads)
8. [Redirects and navigation](#8-redirects-and-navigation)
9. [Calling an action without a hook](#9-calling-an-action-without-a-hook)

---

## 1. `useAction` — the default

```tsx
const {
  execute,        // (input) => void — fire and forget; never throws
  executeAsync,   // (input) => Promise<Result> — throws on server error
  result,         // { data } | { validationErrors } | { serverError } — at most one
  input,          // last input passed to execute
  status,         // 'idle' | 'executing' | 'hasSucceeded' | 'hasErrored' | 'hasNavigated'
  reset,          // () => void — back to idle, discards an in-flight call
  isPending,      // executing OR in a React transition — use this for buttons
  isExecuting,
  hasSucceeded,
  hasErrored,
  hasNavigated,
} = useAction(myAction, {
  onExecute: ({ input }) => {},
  onSuccess: ({ data, input }) => {},
  onError: ({ error, input }) => {},        // error.serverError | error.validationErrors
  onNavigation: ({ navigationKind }) => {}, // 'redirect' | 'notFound' | 'forbidden' | 'unauthorized'
  onSettled: ({ result, input }) => {},     // always last, like finally
})
```

Callback order: `onExecute` → exactly one of `onSuccess` / `onError` / `onNavigation` → `onSettled`.

`status` and the booleans are a discriminated union with `result`, so a check narrows it:

```tsx
if (hasSucceeded) result.data          // guaranteed present
if (hasErrored && result.serverError)  // validationErrors narrowed away
```

Two habits that keep components clean:

- **Use `isPending`, not `isExecuting`,** for disabling buttons — it also covers the React transition after the action resolves, so the button doesn't flicker enabled while the page re-renders with fresh data.
- **Put user feedback in the callbacks, not in render.** Reading `result.serverError` during render fires a toast again on every re-render.

`reset()` matters for dialogs: reopening a modal that still holds `hasErrored` shows a stale error, so reset on close.

---

## 2. TanStack Form + `executeAsync`

The only change from the Vite version of a form (`tanstack-form`) is the body of `onSubmit`: `mutation.mutateAsync(value)` becomes `executeAsync(value)`.

```tsx
'use client'
import { useAction } from 'next-safe-action/hooks'
import { useRouter } from 'next/navigation'
import { createYourFeature } from '@/features/your-feature/actions'
import { getCreateYourFeatureSchema } from '@/features/your-feature/schemas/your-feature.schema'

export function YourFeatureForm() {
  const { t } = useTranslation()
  const router = useRouter()
  const formRef = useRef<HTMLFormElement>(null)
  const { showSuccess, showError } = useSnackbar()
  const { translateBusinessError } = useAPIErrorTranslator()
  const schema = getCreateYourFeatureSchema(t)

  const { executeAsync, isPending } = useAction(createYourFeature)

  const form = useAppForm({
    ...yourFeatureFormOptions,
    validators: { onChange: schema },
    onSubmitInvalid: createOnSubmitInvalidFocusHandler(() => formRef.current),
    onSubmit: async ({ value }) => {
      const result = await executeAsync(value).catch((error) => {
        showError(translateBusinessError('INTERNAL', String(error)))
        return undefined
      })
      if (!result) return

      if (result.validationErrors) {
        // The client already validated with the same schema, so this means the
        // server rejected something the client couldn't know (uniqueness, business rules).
        const { formErrors, fieldErrors } = result.validationErrors
        showError([...(formErrors ?? []), ...Object.values(fieldErrors ?? {}).flat()].map(t).join('\n'))
        return
      }
      if (result.serverError) {
        showError(translateBusinessError(result.serverError.status, result.serverError.message))
        return
      }

      showSuccess(t('yourFeature.createSuccess'))
      router.push('/section/your-features')
    },
  })

  return (
    <form.AppForm>
      <Box component="form" ref={formRef} onSubmit={(e) => { e.preventDefault(); form.handleSubmit() }} noValidate>
        <form.AppField name="name">
          {(field) => <field.TextField label={t('yourFeature.name')} required />}
        </form.AppField>
        <form.SubmitButton label={t('common.save')} loading={isPending} />
      </Box>
    </form.AppForm>
  )
}
```

Notes on the shape of this:

- **`executeAsync` throws on server errors**, unlike `execute`. The `.catch` above is the safety net; the `result.serverError` branch handles the normal case where the error was returned rather than thrown.
- **Handle the result inside `onSubmit` rather than in `useAction` callbacks** when the form needs to stay open on failure — you keep the success/failure decision in one place and the form's `isSubmitting` stays true until you're done.
- **Attaching server validation errors to fields** (rather than a toast) is done with `form.setFieldMeta(name, …)` to write an `errorMap` entry — check the installed TanStack Form version's API before relying on it. Because the same Zod schema runs on both sides, this path is rare; a toast is an acceptable default.

For an **edit** form, the only differences are `defaultValues` seeded from the server-fetched record and the action being `updateYourFeature` with the id included in the input.

---

## 3. Delete with a confirm dialog

```tsx
const { execute, isPending } = useAction(deleteYourFeature, {
  onSuccess: () => {
    showSuccess(t('yourFeature.deleteSuccess'))
    setOpen(false)
  },
  onError: ({ error }) => {
    if (error.serverError) showError(translateBusinessError(error.serverError.status, error.serverError.message))
  },
})

<ConfirmDialog
  open={open}
  loading={isPending}
  onConfirm={() => execute({ id })}
  onClose={() => setOpen(false)}
/>
```

No `router.refresh()` is needed — `revalidatePath` inside the action already re-renders the Server Component that lists the rows.

---

## 4. `useStateAction` — `<form action={formAction}>`

Requires the action to be defined with `.stateAction()` instead of `.action()`. The server code then also receives `prevResult`, which is what makes multi-step and retry-aware forms possible.

```ts
export const loginAction = actionClient
  .metadata({ actionName: 'login' })
  .inputSchema(loginSchema)
  .stateAction(async ({ parsedInput }, { prevResult }) => {
    const attempts = (prevResult.data?.attempts ?? 0) + 1
    const user = await authService.login(parsedInput)
    return { userId: user.id, attempts }
  })
```

```tsx
const { formAction, result, isPending, hasSucceeded, reset } = useStateAction(loginAction, {
  onSuccess: ({ data }) => router.push('/dashboard'),
})

<form action={formAction}>
  <input name="email" />
  {result.validationErrors?.fieldErrors.email?.[0] && <p>{t(result.validationErrors.fieldErrors.email[0])}</p>}
  <button type="submit" disabled={isPending}>{t('common.submit')}</button>
</form>
```

The input arrives as `FormData`, so the schema must accept it — see `references/zod-schemas.md` → FormData.

`useStateAction` does **not** give you no-JS progressive enhancement: the hook wraps the action in a client function to intercept navigation. If the form must work before hydration, use section 5.

---

## 5. `useActionState` — forms that work without JS

React's own hook, no next-safe-action hook involved. The action must still be a `.stateAction()`.

```tsx
const [result, dispatch, isPending] = useActionState(loginAction, {})

<form action={dispatch}>
  <input name="email" />
  {result.validationErrors?.fieldErrors.email?.[0] && <p>{t(result.validationErrors.fieldErrors.email[0])}</p>}
  <button type="submit" disabled={isPending}>{t('common.submit')}</button>
</form>
```

The trade-off: the form submits natively before hydration, but there are no lifecycle callbacks, no `reset()`, and no navigation tracking. Reserve it for genuinely public pages (login, contact) where a slow connection shouldn't break submission. Admin screens behind auth don't need it.

Since there's no client-side `t` before hydration, this is the case where the action should produce **translated** messages itself — use the async schema factory with a server-side translator (`references/zod-schemas.md`).

---

## 6. `useOptimisticAction` — instant feedback

For toggles, reordering, and "add to list" where waiting for the round-trip feels broken.

```tsx
const { execute, optimisticState } = useOptimisticAction(toggleFavorite, {
  currentState: { favorited },                        // from the Server Component
  updateFn: (state) => ({ favorited: !state.favorited }), // pure, runs during render
  onError: () => showError(t('common.errorOccurred')),
})

<IconButton onClick={() => execute({ id })}>
  {optimisticState.favorited ? <StarIcon /> : <StarBorderIcon />}
</IconButton>
```

`currentState` comes down as a prop from the Server Component; when the action's `revalidatePath` lands, the prop updates with real data and the optimistic value is replaced. On failure it reverts automatically — no manual rollback. `updateFn` must be pure; it runs during React's render.

---

## 7. File uploads

Server Actions carry `FormData`, so a file is just another field — but Next.js caps a Server Action body at **1 MB** by default (`serverActions.bodySizeLimit` in `next.config`). Above that, or for anything user-facing and large, get a presigned URL from the Go backend and upload straight to S3/MinIO from the browser (see `backend-file-upload`), then send only the resulting key through the action.

For small files:

```ts
'use server'
import { zfd } from 'zod-form-data'

const uploadSchema = zfd.formData({
  name: zfd.text(z.string().min(1, 'validation.required')),
  file: zfd.file(z.file().max(1_000_000, 'validation.fileTooLarge')),
})

export const uploadAttachment = authAction
  .metadata({ actionName: 'uploadAttachment' })
  .inputSchema(uploadSchema)
  .action(async ({ parsedInput: { name, file }, ctx }) => {
    const body = new FormData()
    body.append('name', name)
    body.append('file', file)
    return attachmentService.upload(body, ctx.token)
  })
```

```tsx
<form onSubmit={(e) => { e.preventDefault(); execute(new FormData(e.currentTarget)) }}>
  <input name="name" />
  <input name="file" type="file" />
</form>
```

`zod-form-data` (`bun add zod-form-data`) handles the `FormData` → object coercion; without it every field arrives as a string.

---

## 8. Redirects and navigation

Two ways to navigate after a mutation, and they behave differently:

| Approach | Behavior |
|---|---|
| `redirect('/path')` **inside the action** | Next.js navigates. `onSuccess` does **not** fire — it's a navigation, not a success. Use `onNavigation`/`onSettled` for cleanup. Nothing after `redirect()` in the action runs, so call `revalidatePath` before it. |
| `router.push('/path')` in **`onSuccess`** | Normal success flow, toast fires, you control the timing. Preferred when the user should see a confirmation. |

`notFound()`, `forbidden()`, and `unauthorized()` behave the same way and set `navigationKind` accordingly. Setting `throwOnNavigation: true` sends them to the nearest error boundary (Next's 404/403/401 pages) — but then `onNavigation` and `onSettled` can't fire at all, because the throw happens during render, before effects commit. If a side effect must run, use the action's own server-side `onNavigation` callback.

---

## 9. Calling an action without a hook

From a Server Component, or an event handler that needs no reactive state:

```tsx
const result = await createYourFeature(input)
if (result?.data) { /* … */ }
else if (result?.validationErrors) { /* … */ }
else if (result?.serverError) { /* … */ }
```

An action that returns nothing yields `{}` on success, not `{ data: undefined }` — so for void actions, discriminate by the **absence of errors**, not by truthy `data`.
