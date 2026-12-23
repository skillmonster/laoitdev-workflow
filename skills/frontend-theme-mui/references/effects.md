# Effects in MUI

Rules (which effect, for which Personality) live in `ui-design/references/effects.md`; this file says how to build them. The design system, `conventions:` and the installed MUI version override it: read the major from `package.json` and `v7.md` or `v9.md` first. Checked by running code against MUI 7.3.11 (the AMIS project): `alpha` is exported from `@mui/material/styles`; `theme.shadows` has 25 entries (0 to 24); `sx` passes `backdropFilter` through as plain CSS; `sx={{ boxShadow: 3 }}` resolves to `theme.shadows[3]`; `borderRadius: 2` resolves to twice `theme.shape.borderRadius` (4 by default, so 8). MUI 9 was not checked: run `scripts/mui-probe.sh` there.

| Effect | How |
|---|---|
| Border | `Paper variant="outlined"`, or `sx={{ border: 1, borderColor: 'divider' }}` |
| Shadow | `Paper elevation={n}` or `sx={{ boxShadow: (theme) => theme.shadows[n] }}`. Use the project's chosen levels only; `Card` and `Button` defaults come from the theme `components` overrides (`disableElevation` on buttons) |
| Transparency | `alpha(theme.palette.primary.main, 0.08)` from `@mui/material/styles`, never a literal `rgba`; opacity for disabled comes from the component's own disabled state |
| Blur | `sx={{ backdropFilter: 'blur(...)', bgcolor: alpha(theme.palette.background.paper, ...) }}` on a sticky `AppBar` or overlay only. The blur value is `none` until the design system names one: ask |
| Gradient | `sx={{ background: ... }}` built from palette colors, Customer app and Self-serve only (`ui-design` effects.md) |
| Radius | `theme.shape.borderRadius` through `sx={{ borderRadius: n }}` (a multiplier of the theme value); no literal pixels |
| Hover shadow | `theme.transitions.create('box-shadow', ...)` with the durations of `motion.md` here |
| Reduced contrast modes | keep a border on every elevated surface so it survives forced-colors |
