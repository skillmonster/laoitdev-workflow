# The `sx` Prop — Why & How

## Why `sx` Is the Rule

MUI v9 removed system shorthand props from every component (including `Box` and `Grid`); MUI v7 still accepts them. `sx` works on both, so all new code uses it for spacing, colors, responsive styles, and pseudo-classes. Which forms exist on which major is in `v7.md` / `v9.md`.

```tsx
// ❌ Type errors in v9 (still compile in v7 — do not write them)
<Stack mt={2} />
<Typography mb={2} />
<Box p={3} bgcolor="background.paper" />

// ✅ Always use sx
<Stack sx={{ mt: 2 }} />
<Typography sx={{ color: 'primary.main' }} />
<Box sx={{ p: 3, bgcolor: 'background.paper' }} />
```

---

## Spacing

Values map to `theme.spacing(n)` — base is 8px:

```tsx
sx={{ m: 2 }}         // margin: 16px (2 × 8px)
sx={{ p: 3 }}         // padding: 24px
sx={{ px: 2 }}        // paddingLeft + paddingRight: 16px
sx={{ py: 1.5 }}      // paddingTop + paddingBottom: 12px
sx={{ mt: 0.5 }}      // marginTop: 4px
sx={{ mb: 3 }}        // marginBottom: 24px
sx={{ gap: 1.5 }}     // gap: 12px (inside flex/grid)
```

---

## Theme Color Tokens

Reference palette tokens directly by string — MUI resolves them against the active theme:

```tsx
sx={{ color: 'text.primary' }}
sx={{ color: 'text.secondary' }}
sx={{ color: 'primary.main' }}
sx={{ color: 'error.main' }}
sx={{ bgcolor: 'background.paper' }}
sx={{ bgcolor: 'background.default' }}
sx={{ bgcolor: 'primary.main' }}
sx={{ borderColor: 'divider' }}
sx={{ borderColor: 'primary.main' }}
```

---

## Responsive Values

Pass an object keyed by breakpoint. Values cascade up — `xs` applies to all sizes unless overridden:

```tsx
sx={{
  fontSize: { xs: '0.875rem', md: '1rem' },
  px: { xs: 2, sm: 3, md: 4 },
  display: { xs: 'none', md: 'flex' },
  flexDirection: { xs: 'column', sm: 'row' },
  width: { xs: '100%', md: 'auto' },
}}
```

---

## Theme Callback

Use a callback when you need computed theme values not available as tokens:

```tsx
sx={{ bgcolor: (theme) => theme.palette.action.hover }}
sx={{ boxShadow: (theme) => theme.shadows[3] }}
sx={{ transition: (theme) => theme.transitions.create(['border-color', 'box-shadow']) }}
```

---

## Pseudo-classes and Nested Selectors

```tsx
sx={{
  cursor: 'pointer',
  '&:hover': {
    bgcolor: 'action.hover',
    borderColor: 'primary.main',
  },
  '&:active': { bgcolor: 'action.selected' },
  '&:focus-visible': { outline: '2px solid', outlineColor: 'primary.main' },
  '&::before': { content: '""', display: 'block', width: 4, bgcolor: 'primary.main' },

  // Target child MUI components
  '& .MuiTypography-root': { fontWeight: 600 },
  '& .MuiChip-root': { borderRadius: 1 },
}}
```

---

## Border Shorthand

MUI's sx resolves `border` strings but `borderColor` uses theme tokens separately:

```tsx
{/* Combine for clean bordered cards */}
sx={{
  border: '1px solid',
  borderColor: 'divider',
  borderRadius: 2,
  '&:hover': { borderColor: 'primary.main' },
}}
```

---

## Common Patterns

```tsx
{/* Center content */}
sx={{ display: 'flex', alignItems: 'center', justifyContent: 'center' }}

{/* Sticky element */}
sx={{ position: 'sticky', top: 0, zIndex: 1, bgcolor: 'background.paper' }}

{/* Truncate text */}
sx={{ overflow: 'hidden', textOverflow: 'ellipsis', whiteSpace: 'nowrap' }}

{/* Hide on mobile */}
sx={{ display: { xs: 'none', md: 'block' } }}

{/* Full width on mobile, auto on desktop */}
sx={{ width: { xs: '100%', sm: 'auto' } }}

{/* Decorative circle — used in hero sections */}
sx={{
  '&::before': {
    content: '""', position: 'absolute', top: 0, right: 0,
    width: 200, height: 200,
    bgcolor: 'rgba(255,255,255,0.05)', borderRadius: '50%',
    transform: 'translate(35%, -35%)',
  },
}}
```
