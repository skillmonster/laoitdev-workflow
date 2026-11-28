# Core Components — Typography, Paper, Button, Link

## Typography

Renders text with semantic variants. Always prefer it over raw `<p>` or `<h*>` to stay within the theme.

```tsx
import { Typography } from '@mui/material'
```

### Variants

| Variant | Default element | Use |
|---|---|---|
| `h1`–`h6` | `<h1>`–`<h6>` | Headings |
| `subtitle1`, `subtitle2` | `<h6>` | Subheadings |
| `body1` | `<p>` | Main body text |
| `body2` | `<p>` | Secondary text |
| `caption` | `<span>` | Labels, metadata |
| `overline` | `<span>` | Uppercase section labels |
| `button` | `<span>` | Button text |

### Decouple visual style from semantic element

```tsx
{/* Visually h4, semantically h2 */}
<Typography variant="h4" component="h2">Section Title</Typography>

{/* Inline span instead of block p */}
<Typography variant="body2" component="span">Inline text</Typography>
```

### Common props

```tsx
{/* Bottom margin (0.35em) */}
<Typography variant="h6" gutterBottom>Section</Typography>

{/* Single line with ellipsis */}
<Typography noWrap>Very long text...</Typography>

{/* Alignment */}
<Typography align="center">Centered</Typography>
<Typography align="right">Right-aligned</Typography>

{/* Color via sx — project convention (Button's color prop only takes palette names) */}
<Typography variant="body2" sx={{ color: 'text.secondary' }}>Label</Typography>
<Typography variant="h6" sx={{ color: 'primary.main', fontWeight: 600 }}>Heading</Typography>
```

> Put colors in `sx`. `Typography` and `Link` accept `color="primary.main"` on v7 and v9, but `Button` does not (`color` takes palette names such as `"primary"`), so one rule — `sx` — is used everywhere.

---

## Paper

Elevated surface for cards, form sections, panels, and dialogs.

```tsx
import { Paper } from '@mui/material'
```

### Props

| Prop | Values | Default | Description |
|---|---|---|---|
| `elevation` | 0–24 | `1` | Shadow depth |
| `variant` | `'elevation'` \| `'outlined'` | `'elevation'` | Style mode |
| `square` | boolean | `false` | Sharp corners when `true` |

### Usage patterns

```tsx
{/* Standard card surface */}
<Paper sx={{ p: 3 }}>Content</Paper>

{/* No shadow, thin border */}
<Paper variant="outlined" sx={{ p: 2 }}>Outlined panel</Paper>

{/* No shadow (used for hero sections) */}
<Paper elevation={0} sx={{ bgcolor: 'primary.main', color: 'white', p: 3 }}>
  Hero header
</Paper>

{/* Higher elevation */}
<Paper elevation={8} sx={{ p: 3 }}>Floating panel</Paper>
```

### Section wrapper pattern (used in forms and detail pages)

```tsx
<Paper sx={{ p: 3, mb: 3 }}>
  <Typography variant="h6" gutterBottom color="primary" sx={{ fontWeight: 600 }}>
    Section Title
  </Typography>
  <Divider sx={{ mb: 3 }} />
  {/* fields or content */}
</Paper>
```

---

## Button

```tsx
import { Button, IconButton, ButtonGroup } from '@mui/material'
```

### Variants

```tsx
{/* High emphasis — primary actions */}
<Button variant="contained">Save</Button>
<Button variant="contained" color="error">Delete</Button>
<Button variant="contained" color="success">Approve</Button>

{/* Medium emphasis — secondary actions */}
<Button variant="outlined">Cancel</Button>
<Button variant="outlined" color="secondary">Reset</Button>

{/* Low emphasis — in dialogs, inline text areas */}
<Button variant="text">Learn more</Button>
```

### Icons

```tsx
<Button variant="contained" startIcon={<AddIcon />}>Create Event</Button>
<Button variant="outlined" startIcon={<ArrowBackIcon />}>Back</Button>
<Button variant="text" endIcon={<OpenInNewIcon />}>View details</Button>
```

### Sizes

```tsx
<Button size="small">Small</Button>
<Button size="medium">Medium</Button>   {/* default */}
<Button size="large">Large</Button>
```

### Loading state

The button stays in the DOM during loading (prevents layout shift) and is automatically disabled.

```tsx
<Button variant="contained" loading={mutation.isPending}>Save</Button>
```

### As router link

```tsx
import { Link as RouterLink } from '@tanstack/react-router'

<Button component={RouterLink} to="/admin/events" variant="contained" startIcon={<AddIcon />}>
  Go to Events
</Button>
```

### IconButton — icon-only actions

```tsx
{/* Default */}
<IconButton onClick={handleEdit} size="small" aria-label="edit">
  <EditIcon fontSize="small" />
</IconButton>

{/* Colored */}
<IconButton color="error" onClick={handleDelete}>
  <DeleteIcon />
</IconButton>
```

---

## Link

`Link` builds on `Typography` — it inherits all typography props.

```tsx
import { Link } from '@mui/material'
```

### Underline options

```tsx
<Link href="/path" underline="always">Always underlined</Link>     {/* default */}
<Link href="/path" underline="hover">Underlines on hover</Link>    {/* common UX choice */}
<Link href="/path" underline="none">No underline</Link>
```

### Color and variant

```tsx
<Link href="/path" color="primary">Primary link</Link>
<Link href="/path" color="text.secondary" variant="body2">Subtle link</Link>
<Link href="/path" color="inherit">Inherits parent color</Link>
```

### As a button (no href — JS handler)

```tsx
<Link component="button" variant="body2" onClick={handleClick}>
  Reset password
</Link>
```

### As TanStack Router link

```tsx
import { Link as RouterLink } from '@tanstack/react-router'

<Link component={RouterLink} to="/admin/events/$eventId" params={{ eventId: id }} underline="hover">
  View Event
</Link>
```
