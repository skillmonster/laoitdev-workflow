# Layout — Stack & Grid v2

## Stack — Flex Layout

`Stack` arranges children along one axis using flexbox. Prefer it over `Box display:flex` for spacing groups of elements.

```tsx
import { Stack, Divider } from '@mui/material'
```

### Props

| Prop | Type | Default | Description |
|---|---|---|---|
| `direction` | `'row'` \| `'column'` \| responsive | `'column'` | Layout axis |
| `spacing` | number \| responsive | `0` | Gap between children (uses `theme.spacing`) |
| `divider` | ReactNode | — | Element inserted between each child |
| `useFlexGap` | boolean | `false` | Use CSS `gap` instead of margin-based spacing |
| `flexWrap` | string | — | `'wrap'`, `'nowrap'`, etc. |

### Common patterns

```tsx
{/* Vertical stack — default */}
<Stack spacing={2}>
  <TextField label="Name" />
  <TextField label="Email" />
</Stack>

{/* Horizontal row */}
<Stack direction="row" spacing={1} alignItems="center">
  <Avatar />
  <Typography>John Doe</Typography>
</Stack>

{/* Row with separator */}
<Stack direction="row" spacing={1} divider={<Divider orientation="vertical" flexItem />}>
  <Chip label="Tag 1" />
  <Chip label="Tag 2" />
</Stack>

{/* Responsive: column on mobile, row on desktop */}
<Stack direction={{ xs: 'column', sm: 'row' }} spacing={{ xs: 1, sm: 2 }} useFlexGap>
  <Button variant="outlined">Cancel</Button>
  <Button variant="contained">Save</Button>
</Stack>

{/* Space between — use sx for justify */}
<Stack direction="row" justifyContent="space-between" alignItems="center">
  <Typography variant="h6">Title</Typography>
  <IconButton><EditIcon /></IconButton>
</Stack>

{/* Wrapping chip row */}
<Stack direction="row" flexWrap="wrap" gap={1} useFlexGap>
  {tags.map((tag) => <Chip key={tag} label={tag} />)}
</Stack>
```

> `useFlexGap` avoids margin collapsing issues — enable per-component or globally in the theme.

> If children overflow with `white-space: nowrap`, add `sx={{ minWidth: 0 }}` to the overflowing child.

> `direction` and `spacing` are `Stack` props and stay on every version. System props such as `mt`, `alignItems` and `bgcolor` directly on `<Stack>` are removed in v9 (still accepted on v7) — use `sx`.

---

## Grid v2 — Responsive Columns

Grid v2 is a 12-column flexbox layout. Use `container` on the wrapper and `size` on each item. The legacy `item`, `xs`, `sm`, `md`, `lg`, `xl` props are type errors on `Grid` in v7 and v9 (v7 still ships the old API as `GridLegacy`; v9 removed it).

```tsx
import { Grid } from '@mui/material'
```

### Container + size

```tsx
<Grid container spacing={3}>
  <Grid size={{ xs: 12, md: 6 }}>
    <TextField label="First Name" fullWidth />
  </Grid>
  <Grid size={{ xs: 12, md: 6 }}>
    <TextField label="Last Name" fullWidth />
  </Grid>
  <Grid size={12}>
    <TextField label="Email" fullWidth />
  </Grid>
</Grid>
```

### `size` special values

```tsx
{/* Equal-width columns — each grows to fill remaining space */}
<Grid container>
  <Grid size="grow"><Card>A</Card></Grid>
  <Grid size="grow"><Card>B</Card></Grid>
  <Grid size="grow"><Card>C</Card></Grid>
</Grid>

{/* Auto — shrinks to content width */}
<Grid size="auto">
  <Avatar />
</Grid>
```

### Offset — push items rightward

```tsx
<Grid container>
  <Grid size={{ xs: 12, md: 8 }}>Main content</Grid>
  <Grid size={{ xs: 12, md: 3 }} offset={{ xs: 0, md: 1 }}>Sidebar</Grid>
</Grid>

{/* Push to far right */}
<Grid size="auto" offset="auto">
  <Button>Save</Button>
</Grid>
```

### Spacing control

```tsx
{/* Uniform gap */}
<Grid container spacing={2}>

{/* Different row/column gaps */}
<Grid container rowSpacing={1} columnSpacing={3}>
```

### Nested grids

A grid item can be a container itself:

```tsx
<Grid container spacing={3}>
  <Grid size={{ xs: 12, md: 8 }}>
    <Grid container spacing={2}>       {/* nested container */}
      <Grid size={6}>Left</Grid>
      <Grid size={6}>Right</Grid>
    </Grid>
  </Grid>
  <Grid size={{ xs: 12, md: 4 }}>
    Sidebar
  </Grid>
</Grid>
```

### Responsive breakpoints

Five defaults: `xs` (0px), `sm` (600px), `md` (900px), `lg` (1200px), `xl` (1536px).

```tsx
<Grid size={{ xs: 12, sm: 6, md: 4, lg: 3 }}>
  <Card />
</Grid>
```

---

## Mobile-First Responsive Checklist

Design for `xs` (~375px) first, then scale up — never desktop-first.

- **Touch targets**: main controls at least 44×44px (team default, `ui-design` `references/responsive.md` section 3). A primary button may be `minHeight: 48` only when the design system or the screen spec says so; dense back-office screens keep 44.
- **No horizontal scroll** at any breakpoint. On mobile, prefer cards/lists over dense tables.
- **Responsive images**: `sx={{ width: '100%', height: 'auto' }}`.
- **Responsive spacing**: `sx={{ p: { xs: 2, md: 4 } }}` — never fixed pixel padding.
- **Behavior changes**: `useMediaQuery(theme.breakpoints.down('md'))` when layout alone isn't enough.
- **Dialogs**: `fullScreen` on mobile. **Text fields**: `fullWidth` on mobile.

### Navigation by breakpoint

| Breakpoint | Pattern |
|---|---|
| `xs` / `sm` | Bottom navigation or drawer |
| `md` | Side drawer / rail |
| `lg` / `xl` | Persistent sidebar or top nav |
