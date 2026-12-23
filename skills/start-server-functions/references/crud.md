# A CRUD feature on Start (no TanStack Query)

Checked end to end in a dry run: a production build, a fake Go API, `curl` probes and a real browser (login, create, duplicate name, edit, delete, sign out). Query is not installed here; with Query on, read `tanstack-query` and replace `router.invalidate()` with `invalidateQueries`.

## Files of one feature (`categories`)

```
features/categories/
├── types/category.types.ts            type Category = { id, name, description }
├── schemas/category.schema.ts         Zod: input, update (input + id), id
├── server/categories.functions.ts     list, create, update, delete (createServerFn wrappers)
└── components/CategoryForm.tsx, CategoryTable.tsx
routes/_layout/categories.tsx          loader + page; routing and wiring only
```

The route file holds no business rule: it calls the loader, owns the edit state and the error text, and passes handlers down.

## Server functions

Authentication is the global `globalAuth` (no `.middleware()` in the file). Every one wraps the Go API call in `try { ... } catch (e) { return failApi(e) }` and has `.validator()` when it takes input. The list function uses `failApi(e, { onForbidden: 'redirect' })` because a `403` there means the page is not allowed. Reads are `GET` with `Cache-Control: private, no-store`; create, update and delete are `POST`.

```ts
export const createCategory = createServerFn({ method: 'POST' })
  .validator(categoryInputSchema)
  .handler(async ({ data, context }) => {
    try { return await apiFor(context.requestId).post<Category>('categories', data) }
    catch (e) { return failApi(e) }
  })
```

- Put a path parameter through `encodeURIComponent`.
- Do not copy the Go API's rules (unique name, who may delete) into the handler. Pass its code to the UI.
- Update takes `{ id, ...fields }`; split the id off before the body goes to the API.

## The page

```tsx
export const Route = createFileRoute('/_layout/categories')({ loader: () => listCategories(), component: Page })

async function run(fn: () => Promise<unknown>): Promise<boolean> {
  setError(null)
  try { await fn(); await router.invalidate({ sync: true }); return true }   // sync: wait until the new loader data is there
  catch (e) { setError((e as Error).message); return false }   // a code such as category_exists: map it to a translated text
}
```

- Without `sync: true` the promise resolves before the list request ends, so "added" is announced over the old list.
- `useServerFn(createCategory)` for each write; delete and edit buttons call `run(...)` too.
- **Reset the form only when `run` returned `true`.** A form that clears itself after an error makes the user type it all again *(this was a bug in the first dry run)*. In `tanstack-form`: `if (await onSubmit(value)) form.reset()`.
- Give the form `key={editing?.id ?? 'new'}` so switching between create and edit remounts it with the right initial values.
- A delete needs a confirm dialog in the real app (`ConfirmDialog` of the shared providers); the dry run had none.
- The page declares its permission in `beforeLoad` (`requirePermission(context.me, 'categories:read')`) and hides the form and the Edit/Delete buttons without `categories:write`. See `auth-bff.md`.
- Show `error` with `role="alert"`. Never print `error.message` from anything but your own codes (see `start-standard` → `references/errors.md`).

## Probes to run for a feature like this

P1 (no cookie), P10 (a user without the permission), P2 (valid cookie: data, `private, no-store`, a header `x-request-id` sent to the page arrives at the Go API), P3 to P5 (CSRF), P7 (`/categories` without a cookie → `307` to `/login`), and one with a cookie the Go API rejects (expect `307` to `/login` and `Set-Cookie: session=; Max-Age=0`). Commands: `probes.md`.
