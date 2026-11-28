# Motion in shadcn/ui (Tailwind v4)

Values and rules live in `ui-design/references/motion.md`; this file says how to build them. `conventions:`, the design system and the installed packages override it: read `package.json` first. Class names below can change between versions of `tw-animate-css` and Tailwind, so check the installed one.

- **Built-in motion.** Dialog, Sheet, Dropdown, Popover, Tooltip and Select already animate through `tw-animate-css` classes on the component (`animate-in`, `animate-out`, `fade-in-0`, `zoom-in-95`, `slide-in-from-top-2`), keyed by `data-[state=open]:` on the Radix variant and `data-open:` on Base UI. Do not restyle them; change the project's `components/ui/*` copy only for a design-system rule.
- **CSS first.** Hover, focus and color changes use `transition-colors`, `transition-opacity` or `transition-transform` with `duration-150` and `ease-out`.
- **Reduced motion.** Put the `motion-reduce:` variant on every custom animation (`motion-reduce:transition-none`, `motion-reduce:animate-none`).
- **Layout, reorder, spring, drag.** Use the `motion` package (`import { motion } from 'motion/react'`) only when it is in `package.json`. An older project may have `framer-motion` instead; use the one installed. Wrap the app once in `<MotionConfig reducedMotion="user">`. Use the `layout` prop for reorder and `AnimatePresence` for exits, with `transition={{ duration: 0.2, ease: 'easeOut' }}` taken from the table. Springs are for drag and reorder, plus a press or toggle with little overshoot when `ui-design` `references/motion.md` section 3 allows it (Customer app, Self-serve); in CSS that is a `cubic-bezier` whose control point stays at 1.15 or below.
- **Skeleton.** The shadcn `Skeleton` pulses with `animate-pulse`; add `motion-reduce:animate-none`.
- **No new dependency.** When neither CSS nor an installed library can do it, put the need under `Open questions`.
