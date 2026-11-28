# Updating Nested State

## How `set` merges

`set({ firstName: 'Ada' })` shallowly merges into state, so untouched top-level fields stay (docs). The merge is **one level deep**: `set({ filter: { page: 2 } })` replaces the whole `filter` object.

## Three ways to update a nested value

### 1. Spread each level (default for 1–2 levels)

```ts
set((s) => ({ filter: { ...s.filter, page: 2 } }))
set((s) => ({ a: { ...s.a, b: { ...s.a.b, n: s.a.b.n + 1 } } }))   // 3 levels already hard to read
```

Plain and dependency-free. The docs call the deeply nested version "very long".

### 2. Immer middleware (default for 3+ levels or arrays of objects)

Install `immer` as a direct dependency — the middleware requires it (docs).

```ts
import { create } from 'zustand'
import { immer } from 'zustand/middleware/immer'

type State = { todos: Record<string, { done: boolean }> }
type Actions = { toggle: (id: string) => void }

export const useTodoStore = create<State & Actions>()(
  immer((set) => ({
    todos: {},
    toggle: (id) =>
      set((state) => {
        state.todos[id].done = !state.todos[id].done   // mutate the draft
      }),
  })),
)
```

Use the double call `create<…>()(immer(…))` as with every middleware. The pages read for this skill do not say how `immer` should be ordered relative to `persist`; if you combine them, check the Immer middleware page and test persistence after the change.

**Gotchas (docs):**
- If subscribers do not fire, Immer's rules were broken. Zustand skips subscribers when it sees no change; class instances stored in state must opt in with `[immerable] = true`, otherwise Immer mutates the object directly and Zustand sees the same value.
- Map and Set handling, and what a `set` callback may return, are covered in Immer's own pitfalls page (https://immerjs.github.io/immer/pitfalls), not in the Zustand page.

### 3. optics-ts / Ramda

The docs show `optics-ts` (path optics, no proxies) and Ramda `modifyPath` as alternatives. This codebase does not use them; prefer spreads or Immer unless a project already depends on one.

## Which to choose

| Situation | Use |
|---|---|
| Flat fields | `set({ field })` |
| One nested object | spread |
| Deeply nested or frequent updates of objects inside arrays | Immer |
| Class instances, Map, Set in state | Immer pitfalls page first; consider plain objects instead |

## Sources

- https://zustand.docs.pmnd.rs/learn/guides/updating-state.html
- https://zustand.docs.pmnd.rs/reference/integrations/immer-middleware.html
