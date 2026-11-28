# shadcn on Radix (`style: "new-york"` or `"default"`)

Applies when `components/ui/button.tsx` imports `@radix-ui/react-slot` or `radix-ui`. Read from project source in `kingrome/packages/bo` (separate `@radix-ui/react-*` packages) and `qr/qr-scanner` (the unified `radix-ui` package). Both on Tailwind 4.

## Polymorphism: `asChild`

Components render another element through Radix `Slot` when `asChild` is set:

```tsx
<Button asChild><Link href="/x">Go</Link></Button>
<DialogTrigger asChild><Button>Open</Button></DialogTrigger>
<PopoverTrigger asChild><Button variant="outline">Pick</Button></PopoverTrigger>
```

## Select values are strings

Radix `Select` always emits a **string**. For a numeric field, store option values as strings and convert before `field.handleChange(Number(v))`.

## State styling

Open/closed styling uses `data-[state=open]:` and `data-[state=closed]:` (for example `data-[state=closed]:animate-out data-[state=closed]:fade-out-0`).

## Packages

Follow what the project's `components/ui/*.tsx` already import: separate `@radix-ui/react-*` packages, or the unified `radix-ui` package. Do not mix the two styles in one project.
