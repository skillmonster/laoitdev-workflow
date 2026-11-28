# Layout — Tailwind Flex & Grid

shadcn has **no `Stack` or `Grid` component** (that's MUI). Layout is plain `<div>` + Tailwind utilities.

## Flex (replaces `<Stack>`)

```tsx
// MUI: <Stack direction="row" spacing={2} alignItems="center" justifyContent="space-between" />
<div className="flex items-center justify-between gap-4">…</div>

// vertical stack
<div className="flex flex-col gap-4">…</div>

// wrap
<div className="flex flex-wrap gap-2">…</div>
```

| MUI Stack prop | Tailwind |
|---|---|
| `direction="row"` | `flex` (default row) |
| `direction="column"` | `flex flex-col` |
| `spacing={n}` | `gap-{n}` (2 → `gap-2` = 0.5rem) |
| `alignItems="center"` | `items-center` |
| `justifyContent="space-between"` | `justify-between` |

## Grid (replaces `<Grid size={…}>`)

```tsx
// 12-col responsive grid
<div className="grid grid-cols-1 gap-4 md:grid-cols-2 lg:grid-cols-3">
  <div>…</div>
</div>

// explicit 12-col with spans (closest to MUI Grid size)
<div className="grid grid-cols-12 gap-4">
  <div className="col-span-12 md:col-span-6">…</div>
  <div className="col-span-12 md:col-span-6">…</div>
</div>
```

| MUI | Tailwind |
|---|---|
| `<Grid container spacing={2}>` | `<div className="grid grid-cols-12 gap-2">` |
| `<Grid size={{ xs: 12, md: 6 }}>` | `<div className="col-span-12 md:col-span-6">` |

## Common page shells

```tsx
// Page container
<div className="mx-auto w-full max-w-7xl px-4 py-6">…</div>

// Two-column form/detail
<div className="grid grid-cols-1 gap-6 lg:grid-cols-3">
  <div className="lg:col-span-2">{/* main */}</div>
  <div>{/* sidebar */}</div>
</div>

// Card grid
<div className="grid grid-cols-1 gap-4 sm:grid-cols-2 xl:grid-cols-4">
  {items.map((i) => <Card key={i.id}>…</Card>)}
</div>
```

## Spacing scale

Tailwind spacing unit `n` = `n × 0.25rem` (`gap-4` = 1rem = 16px). The MUI project's base spacing is 8px = `theme.spacing(1)`; the Tailwind equivalent is `gap-2` (0.5rem). Prefer the scale over arbitrary values.

## Page header, sticky footer

The higher-level page patterns (page header, hero, sticky submit footer) map to the same layouts as `frontend-theme-mui`'s `page-patterns.md`, built with these primitives. Sticky submit bar:

```tsx
<div className="sticky bottom-0 flex justify-end gap-2 border-t bg-background/95 px-4 py-3 backdrop-blur">
  <Button variant="outline" onClick={onCancel}>Cancel</Button>
  <form.SubmitButton label={t('common.save')} isLoading={mutation.isPending} />
</div>
```
