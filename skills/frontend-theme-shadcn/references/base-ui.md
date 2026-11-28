# shadcn on Base UI (`style: "base-*"`, for example `base-nova`)

Applies when `components/ui/button.tsx` imports from `@base-ui/react/*`.

**What is verified:** read from the source of three internal projects (`@base-ui/react` ^1.5.0, shadcn CLI 4.x, Tailwind 4). **What is not:** `@base-ui/react` was not installed in any local project, so its prop types were not compiled. Anything outside "Verified" below must be checked in the project's own `components/ui/*.tsx` or the Base UI docs before you rely on it.

## Verified

- Primitives import from `@base-ui/react/<part>`, for example `import { Button as ButtonPrimitive } from "@base-ui/react/button"` and `import { Select as SelectPrimitive } from "@base-ui/react/select"`. There is no Radix and no `Slot`.
- Polymorphism is the **`render` prop**, not `asChild`. These forms exist in real project code:

```tsx
<Button render={<Link href="/" />}>Go</Button>
<DialogPrimitive.Close render={<Button variant="outline" />}>Close</DialogPrimitive.Close>
<SelectPrimitive.Icon render={<ChevronDownIcon className="size-4" />} />
```

Never write `asChild` here: these components do not take it. For triggers, see how the project already does it (for example an existing dialog under `features/*/components/`).

- Open/closed styling uses `data-open:` and `data-closed:` (for example `data-open:animate-in data-closed:animate-out`), not `data-[state=open]:`.
- Components carry `data-slot="..."` attributes; `class-variance-authority` variants and `cn()` work as in the Radix variant.

## Not verified — check before use

- What `Select` emits and accepts (string, typed value, `null`), and the `onValueChange` signature. The `Number(v)` conversions in `form-composition.md` are written for Radix; read the project's `components/ui/select.tsx` before copying them.
- The exact trigger and portal composition for `Dialog`, `Popover`, `DropdownMenu` and `Sheet`. Follow an existing usage in the project.

## Style name is a hint, the import is the truth

A project can say `base-nova` in `components.json` and still hand-write its `button.tsx` with `cva` only (seen in one internal project). Then neither this file nor `radix.md` applies: read the component you are about to use and follow its props.
