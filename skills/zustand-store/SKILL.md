---
name: zustand-store
description: "Shared client-side state with Zustand v5 — decides whether a store is the right tool (vs TanStack Query, URL params, TanStack Form, useState, Context) and how to write one: typed create<T>()(), selectors with useShallow, grouped actions, reset on logout, persist with version/migrate and Zod validation, per-request stores on Next.js and TanStack Start, Immer for nested updates, tests. Use this whenever the user mentions zustand, a store, global or shared state, state shared between distant components, a cart, selected rows, wizard steps, sidebar open/closed, prop drilling, or asks where some client state should live — even if they never say 'Zustand'. Read BEFORE adding any store and before putting API data into client state."
---

# Client State with Zustand

Zustand holds **client state that several components share and that does not belong in the URL**. It does not fetch, cache or validate server data — that is `tanstack-query`.

This skill targets **Zustand v5** (React 18+). Check `zustand` in `package.json` first; v4 differences are in [Versions](#versions).

Rules tagged **(docs)** come from Zustand's official documentation. Rules tagged **(team)** are this codebase's conventions, chosen to fit the other skills — they are not Zustand requirements.

## Core Invariants (always enforced)

- **Never copy server data into a store.** A store that mirrors an API response forces you to rewrite loading, error and refetch logic that `tanstack-query` already gives you. Keep the server data in Query; put only the user's *choices* in the store.
- **Always subscribe with a selector** — `useCartStore((s) => s.items)`, never bare `useCartStore()`. A bare call rerenders the component on every store change.
- **A selector that builds a new object or array must be wrapped in `useShallow`.** In v5 an unwrapped selector that returns a fresh reference each call can loop forever (docs). Import: `import { useShallow } from 'zustand/react/shallow'`.
- **Create with the double call `create<State>()(…)`** — the extra parentheses are what let TypeScript infer middleware types (docs).
- **Export hooks, not the store object (team).** Components get `useCartItems()`, `useCartActions()`. This keeps selectors in one place and stops components reaching into the whole store.
- **Group actions under one `actions` key (team).** The `actions` object never changes identity, so `useCartActions()` never causes a rerender, and `partialize` for persist stays a one-liner.
- **Never define a store as a module-level global on a server-rendered stack (Next.js, TanStack Start)** — a server handles many requests at once and a global store would be shared between users (docs). See `references/nextjs.md`, and `references/start.md` on Start.
- **A persisted store has a `version` and validates what it reads back.** See `references/persist.md`.
- **Reset every store on logout.** Otherwise the next user on the same browser inherits the previous user's state.

## Does this belong in a store?

Ask in this order and stop at the first yes:

| # | Question | Put it in |
|---|---|---|
| 1 | Does it come from the server? | `tanstack-query` (Start or Vite with Query, or Next + Query) / route loaders and server functions (Start without Query) / Server Components (Next native) |
| 2 | Should a shared link or a refresh keep it (page, filter, search text)? | URL — `react-tanstack-router` / `nextjs-nuqs` / `frontend-filter-pattern` |
| 3 | Is it the value of a form being edited? | `tanstack-form` |
| 4 | Does only one component (and its children via props) need it? | `useState` |
| 5 | Is it fixed configuration or a value a provider hands down (theme, snackbar)? | Context, as `core/` and `shared/contexts` already do |
| 6 | Several distant components read or change it, it is not server data and not in the URL? | **Zustand** |

Typical yes-answers for #6: POS cart, seats selected before confirming, multi-step wizard progress, sidebar open/closed, selected rows across a table and a toolbar, a draft the user may leave and come back to.

Do not migrate working Context providers (theme, snackbar) to Zustand just for uniformity.

## Anatomy of a store

```ts
// features/pos/stores/cart.store.ts
import { create } from 'zustand'

type CartItem = { productId: number; qty: number }

type CartState = {
  items: CartItem[]
  actions: {
    add: (productId: number) => void
    remove: (productId: number) => void
    reset: () => void
  }
}

const useCartStore = create<CartState>()((set, _get, store) => ({
  items: [],
  actions: {
    add: (productId) =>
      set((s) => ({
        items: s.items.some((i) => i.productId === productId)
          ? s.items.map((i) => (i.productId === productId ? { ...i, qty: i.qty + 1 } : i))
          : [...s.items, { productId, qty: 1 }],
      })),
    remove: (productId) =>
      set((s) => ({ items: s.items.filter((i) => i.productId !== productId) })),
    reset: () => set(store.getInitialState()),
  },
}))

// Public API — hooks only
export const useCartItems = () => useCartStore((s) => s.items)
export const useCartCount = () => useCartStore((s) => s.items.reduce((n, i) => n + i.qty, 0))
export const useCartActions = () => useCartStore((s) => s.actions)

// For code outside React (logout handler, interceptors)
export const resetCart = () => useCartStore.getState().actions.reset()
```

Why it looks like this:
- `set` merges the object you pass into state **one level deep** (docs), so you only send the fields that changed. Anything deeper is replaced wholesale — see `references/nested-updates.md`.
- `store.getInitialState()` (third argument of the creator) is how a `reset` action returns to the starting state (docs).
- Derive, don't store: `useCartCount` computes the total from `items`. A stored `count` can drift out of sync with `items`.

### Reading several values at once

Prefer separate small hooks. When one component needs two or more values together, wrap the selector in `useShallow`:

```ts
import { useShallow } from 'zustand/react/shallow'

const { items, selectedId } = useCartStore(useShallow((s) => ({ items: s.items, selectedId: s.selectedId })))
```

Without `useShallow` the selector returns a new object each time, which never compares equal under `Object.is`, so the component rerenders on every change (docs).

For a fallback value, define it once outside the selector (`const EMPTY: CartItem[] = []`) so the reference is stable (docs) — the same rule `tanstack-query` has for empty lists.

## Where files live (team)

Follow `feature-architecture` naming: kebab-case file with a role suffix, like `cart.store.ts` next to `cart.service.ts`.

| Scope | Location |
|---|---|
| Used by one feature | `features/<feature>/stores/<name>.store.ts` |
| Used by several features | `shared/stores/<name>.store.ts` |
| App-wide infrastructure (session-like) | `core/stores/` — and `core/` must not import from `features/` |

Re-export the hooks from the folder's `index.ts` like the other layers. This adds `stores/` to the allowed feature subfolders in `feature-architecture`.

## Actions: inside the store

Keep actions inside the store next to their state (docs recommend colocating). The docs also describe module-level action functions that call `setState` — handy for code split and for callers outside React. The `resetCart` helper above is that pattern, used sparingly.

## When a store grows

Split into slices and combine them in one `create`. Apply middleware (persist, devtools, immer) **only on the combined store**, never per slice (docs). Compose as `devtools(persist(…))` — the order the docs show.

Do not split by default. A single 40-line store is easier to read than three slices.

## Reset on logout

1. Call each store's reset (`resetCart()`), or register every store in one place if there are many. The docs show a `create` wrapper that records each store's reset function in a `Set` and a `resetAllStores()` helper.
2. For persisted stores also call `useXStore.persist.clearStorage()` so the saved copy is removed, not only the in-memory state.

`storageCache.clear()` (see `react-standard/references/storage-store.md`) wipes all of localStorage, including persisted stores — but it does not touch the in-memory state, so the reset call is still needed.

## Common mistakes

| Mistake | Fix |
|---|---|
| `useStore()` with no selector | Select the field you need |
| `useStore((s) => ({ a: s.a, b: s.b }))` with no `useShallow` | Wrap in `useShallow`, or use two hooks |
| `useEffect(() => setItems(apiData))` copying a query into the store | Keep it in the query; store only the user's selection (e.g. selected ids) |
| Mutating state in place (`s.items.push(x)`) without Immer | Return a new array, or use Immer (`references/nested-updates.md`) |
| `set({ filter: { page: 2 } })` expecting a deep merge | `set` merges one level; spread the nested object or use Immer |
| Global `create(...)` store in a Next.js App Router or TanStack Start project | Per-request store via provider (`references/nextjs.md`, `references/start.md`) |
| Changing persisted fields without bumping `version` | Bump `version` and add `migrate` (`references/persist.md`) |
| Forgetting to reset on logout | Reset every store and clear persisted storage |

## Versions

- **v5 only:** React 18 minimum; default exports removed; `create` no longer takes a custom equality function as a second argument — use `useShallow` or `createWithEqualityFn` from `zustand/traditional`; `persist` no longer writes the initial state to storage when the store is created (docs, *Migrating to v5*).
- **v4 projects:** the `create<T>()(…)` double call has been required since v4 (docs, *Migrating to v4*). A selector that returns a new reference does not loop on v4 as it does on v5; use `useShallow` on both.
- **`useShallow` import path:** the useShallow guide uses `zustand/react/shallow`, while the v5 migration page writes `zustand/shallow`. Use the guide's path and confirm it resolves in the installed version.
- Default imports (`import create from 'zustand'`) were removed in v5 — use the named import `{ create }` when adapting older snippets.

## References

- `references/persist.md` — persisting to storage: `name`, `version`, `migrate`, `partialize`, Zod validation, hydration
- `references/nextjs.md` — per-request stores and providers for the App Router; hydration mismatches
- `references/start.md` — the same pattern on TanStack Start: where the provider goes, what changes from the Next.js notes
- `references/nested-updates.md` — deep updates with spreads or Immer
- `references/testing.md` — resetting stores between tests, testing components and stores

## Sources

- https://zustand.docs.pmnd.rs/learn/guides/updating-state.html
- https://zustand.docs.pmnd.rs/learn/guides/prevent-rerenders-with-use-shallow.html
- https://zustand.docs.pmnd.rs/learn/guides/how-to-reset-state.html
- https://zustand.docs.pmnd.rs/learn/guides/practice-with-no-store-actions.html
- https://zustand.docs.pmnd.rs/learn/guides/slices-pattern.html
- https://zustand.docs.pmnd.rs/learn/guides/advanced-typescript
- https://zustand.docs.pmnd.rs/reference/migrations/migrating-to-v5
