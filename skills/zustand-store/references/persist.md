# Persisting a Store

Use `persist` for client state the user expects to survive a refresh: preferences, a draft, a half-filled POS cart. Do not persist auth tokens here — they stay in the existing mechanism (`storageCache` + `STORAGE_KEYS`, see `react-standard/references/storage-store.md`).

## Template

```ts
import { create } from 'zustand'
import { persist } from 'zustand/middleware'
import { z } from 'zod'
import { STORAGE_KEYS } from '@/shared/constants'

const persistedSchema = z.object({
  items: z.array(z.object({ productId: z.number(), qty: z.number() })),
})

type CartState = {
  items: { productId: number; qty: number }[]
  actions: { add: (productId: number) => void }
}

const useCartStore = create<CartState>()(
  persist(
    (set) => ({
      items: [],
      actions: { add: (productId) => set((s) => ({ items: [...s.items, { productId, qty: 1 }] })) },
    }),
    {
      name: STORAGE_KEYS.CART,                         // unique key per store
      version: 1,                                      // bump on breaking shape changes
      partialize: (s) => ({ items: s.items }),         // persist data, not actions
      migrate: (persisted, version) => persisted as never, // see "Versioning"
      merge: (persisted, current) => {                 // validate what came from storage
        const parsed = persistedSchema.safeParse(persisted)
        return parsed.success ? { ...current, ...parsed.data } : current
      },
    },
  ),
)
```

What each option does (docs):
- `name` — the storage key; must be unique per store. **(team)** take it from `STORAGE_KEYS` — add the key there, never a raw string.
- `partialize` — picks which fields are written. With actions grouped under `actions`, persist only the data.
- `version` — if the stored version differs from the code's, the stored value is **not used** unless `migrate` handles it.
- `migrate(persisted, version)` — must return state in the latest shape.
- `merge` — custom logic when combining persisted and current state on hydration; the default is a shallow merge.

## Validate the persisted value

The docs warn that `createJSONStorage` uses plain `JSON.parse` with no validation, so corrupted or hand-edited data in storage is not caught, and recommend validating in production — for example with Zod. **(team)** do it in `merge` as in the template: if parsing fails, fall back to the current (initial) state instead of crashing the page. This matches the `.catch` / `safeParse` guidance in `zod-schema`. Zod 4 syntax rules live in that skill.

## Versioning

Changing the shape of persisted fields is a breaking change for anyone with data already saved.

```ts
version: 2,
migrate: (persisted, version) => {
  const state = persisted as Record<string, unknown>
  if (version === 1) {
    state.items = (state.lines as unknown[]) ?? []   // field renamed lines → items
    delete state.lines
  }
  return state as never
},
```

- Rename, remove or retype a persisted field → bump `version` and migrate (docs).
- Adding a new field with a default usually needs no migration, because `merge` keeps the current default.
- Add the change to the release notes: `github-flow` → `references/breaking-changes.md` has a checklist line for persisted local state.

## Hydration

- Synchronous storage (`localStorage`, the default) hydrates when the store is created. Asynchronous storage hydrates later, in a microtask, so a component may render before values arrive (docs).
- `skipHydration: true` turns off automatic hydration; call `useCartStore.persist.rehydrate()` yourself, typically in a `useEffect` on mount.
- `persist.hasHydrated()` returns a boolean (not reactive); `persist.onFinishHydration(cb)` fires when hydration ends and returns an unsubscribe function.
- To wait for hydration, either keep a `_hasHydrated` flag in the store set from `onRehydrateStorage`, or write a small hook that reads `hasHydrated()` and subscribes to `onHydrate` / `onFinishHydration` (docs).
- On Next.js, persisted values change the client render and can cause hydration mismatches — see `nextjs.md`.

## v5 behaviour

`persist` no longer writes the initial state to storage when the store is created. Nothing appears in storage until the first state change (docs, *Migrating to v5*).

## TypeScript

`partialize` changes the type of what is persisted. If persist's mutator type needs it, the docs say passing the persisted type or `unknown` as the second element of the `['zustand/persist', …]` tuple resolves most errors (*Advanced TypeScript*). Prefer fixing `partialize` first.

## Logout

Reset the in-memory state, then remove the saved copy:

```ts
useCartStore.getState().actions.reset()
useCartStore.persist.clearStorage()
```

## Sources

- https://zustand.docs.pmnd.rs/reference/middlewares/persist
- https://zustand.docs.pmnd.rs/reference/integrations/persisting-store-data
- https://zustand.docs.pmnd.rs/reference/migrations/migrating-to-v5
