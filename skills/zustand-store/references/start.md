# Zustand on TanStack Start

Start renders on the server like Next.js, so the rule is the same: **a store is never a module-level global**. A server handles several requests at once; a shared store would show one user's state to another. Use the pattern of `nextjs.md` (a vanilla `createStore` factory, a provider that builds the store with `useState(() => createXStore())`, a consumer hook that keeps the selector rule). This file lists only the differences. Not run on Start; the pattern is plain React and Zustand.

## Differences from the Next.js notes

- **No `'use client'`.** Components are not split into Server and Client Components. Ignore that line and the note about Server Components having no hooks.
- **Where the provider goes.** Mount it in the root route's `component` (inside `<Outlet />`'s parent, next to the i18n provider) or in the layout route that needs it, not in `shellComponent`. `getRouter()` and the render both run per request, so the store is created per request.
- **Initial data.** A store that starts from server values takes them as props, from the route context or loader data (`Route.useLoaderData()`). Anything that is really server data stays in loaders or in TanStack Query (`start-standard`, `tanstack-query`).
- **Persisted stores.** `localStorage` does not exist on the server and a persisted value read during the first render makes the browser output differ from the server HTML. The two options of `nextjs.md` apply as they are: read persisted values after mount, or `skipHydration: true` and `rehydrate()` in an effect, with a placeholder until hydrated (`persist.md`). Reading `localStorage` while rendering also makes the server render fail: the response is HTTP 200 with an empty shell (`start-standard` → `references/rendering.md`).
- **Reset on logout.** Reset the stores and call `router.invalidate()` after the logout server function, so the next user of the same browser starts clean.
