# Motion in MUI

Values and rules live in `ui-design/references/motion.md`; this file says how to build them. `conventions:`, the design system and the installed packages override it: read `package.json` and the project's theme first. Duration names below are MUI's defaults and can be changed by the theme.

- **Built-in motion.** Dialog, Menu, Popover, Tooltip, Snackbar and Drawer animate by themselves. Do not replace their transitions without a design-system rule.
- **Custom reveals.** Use the transition components `Fade`, `Grow`, `Zoom`, `Slide` and `Collapse` (props `in` and `timeout`). Height changes always go through `Collapse`, never through a hand-animated height.
- **CSS transitions.** `theme.transitions.create(['opacity', 'transform'], { duration: theme.transitions.duration.shorter, easing: theme.transitions.easing.easeOut })`. Map the table to the theme durations: `shortest` for hover and toggles, `shorter` for overlays and expand, `short` for dialogs and lists, nothing above `standard`.
- **Reduced motion.** MUI does not honor it by itself. For one element, put `'@media (prefers-reduced-motion: reduce)': { transition: 'none', animation: 'none' }` in its `sx`. For the whole app, set it once in `components.MuiCssBaseline.styleOverrides` as a `@media (prefers-reduced-motion: reduce)` rule on `*, *::before, *::after` that sets `animationDuration` and `transitionDuration` to `0.01ms !important`.
- **Layout, reorder, spring, drag.** Use the `motion` package only when it is in `package.json` (`import { motion, MotionConfig, AnimatePresence } from 'motion/react'`, or `framer-motion` in an older project). Wrap the app once in `<MotionConfig reducedMotion="user">`, use the `layout` prop for reorder and `AnimatePresence` for exits, with durations from the table.
- **Skeleton.** `Skeleton` takes `animation="wave"` or `"pulse"`; pass `animation={false}` when `useMediaQuery('(prefers-reduced-motion: reduce)')` is true.
- **No new dependency.** When neither a MUI transition nor an installed library can do it, put the need under `Open questions`.
