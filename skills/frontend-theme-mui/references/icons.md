# Icons — Packages, Import, Variants

## Packages to Install

| Package | What it provides |
|---|---|
| `@mui/icons-material` | 2,100+ pre-built Material icons as React components |
| `@mui/material` | `SvgIcon` wrapper for custom SVGs (already installed) |

`@mui/icons-material` **must match the major version of `@mui/material`** (check the installed `@mui/material` first; see the Version Router in `SKILL.md`). Use `@mui/icons-material@^7` with MUI 7 and `@mui/icons-material@^9` with MUI 9:

```bash
bun add @mui/icons-material@^<major>
```

> Browse all available icons at https://mui.com/material-ui/material-icons/

`@mui/material` is a peer dependency and must already be installed.

---

## Import Pattern — Always Use Default Import

Default imports give better tree-shaking (smaller bundle). Named imports from the barrel pull in more code.

```tsx
// ✅ Default import — recommended
import AddIcon from '@mui/icons-material/Add'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import EditIcon from '@mui/icons-material/Edit'
import CloseIcon from '@mui/icons-material/Close'

// Also works but larger bundle risk
import { Add, Delete } from '@mui/icons-material'
```

---

## 5 Variants Per Icon

Every Material icon ships in 5 style variants via a suffix:

| Variant | Suffix | Import example |
|---|---|---|
| Filled (default) | *(none)* | `DeleteIcon` from `@mui/icons-material/Delete` |
| Outlined | `Outlined` | `DeleteOutlinedIcon` from `@mui/icons-material/DeleteOutlined` |
| Rounded | `Rounded` | `DeleteRoundedIcon` from `@mui/icons-material/DeleteRounded` |
| Two-tone | `TwoTone` | `DeleteTwoToneIcon` from `@mui/icons-material/DeleteTwoTone` |
| Sharp | `Sharp` | `DeleteSharpIcon` from `@mui/icons-material/DeleteSharp` |

> Icons ending with `Outline` (no "d") exist in v7 and were removed in v9 — always use `Outlined`, which exists on both.

```tsx
// ❌ exists in v7, removed in v9
import InfoOutlineIcon from '@mui/icons-material/InfoOutline'

// ✅
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
```

---

## Sizing

```tsx
<DeleteIcon />                         // default: 24px
<DeleteIcon fontSize="small" />        // 20px
<DeleteIcon fontSize="large" />        // 35px
<DeleteIcon sx={{ fontSize: 40 }} />   // custom size
```

---

## Custom SVG with SvgIcon

When you have a custom SVG path, wrap it in `SvgIcon` to get MUI's size/color/accessibility props:

```tsx
import SvgIcon from '@mui/material/SvgIcon'

function CustomIcon(props) {
  return (
    <SvgIcon {...props}>
      <path d="M10 20v-6h4v6h5v-8h3L12 3 2 12h3v8z" />
    </SvgIcon>
  )
}

// Usage — behaves like any MUI icon
<CustomIcon fontSize="small" sx={{ color: 'primary.main' }} />
```

---

## Common Icons Quick Reference

```tsx
import AddIcon from '@mui/icons-material/Add'
import EditIcon from '@mui/icons-material/Edit'
import DeleteIcon from '@mui/icons-material/Delete'
import DeleteOutlinedIcon from '@mui/icons-material/DeleteOutlined'
import SearchIcon from '@mui/icons-material/Search'
import CloseIcon from '@mui/icons-material/Close'
import ArrowBackIcon from '@mui/icons-material/ArrowBack'
import MoreVertIcon from '@mui/icons-material/MoreVert'
import CheckCircleOutlinedIcon from '@mui/icons-material/CheckCircleOutlined'
import InfoOutlinedIcon from '@mui/icons-material/InfoOutlined'
import WarningAmberOutlinedIcon from '@mui/icons-material/WarningAmberOutlined'
import OpenInNewIcon from '@mui/icons-material/OpenInNew'
import DownloadIcon from '@mui/icons-material/Download'
import RefreshIcon from '@mui/icons-material/Refresh'
import VisibilityIcon from '@mui/icons-material/Visibility'
import FilterListIcon from '@mui/icons-material/FilterList'
```
