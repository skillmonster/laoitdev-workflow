# Effects in shadcn/ui (Tailwind)

Rules (which effect, for which Personality) live in `ui-design/references/effects.md`; this file says how to build them. The design system, `conventions:` and the installed Tailwind version override it. Utility names differ between Tailwind 3 and 4: read the installed version (`node_modules/tailwindcss/package.json`) and the project's `components/ui` files before writing a class name. From the Tailwind upgrade guide ("Renamed utilities", v3 to v4): `shadow-sm` is now `shadow-xs` and `shadow` is now `shadow-sm`; the same shift applies to `drop-shadow`, `blur`, `backdrop-blur` and `rounded`. The bare names still work in v4 but look different, so `shadow-sm` is a larger shadow in v3 than in v4: write the name for the installed major. Backdrop blur scale in v4: `backdrop-blur-xs` (4px), `-sm` (8px), `-md` (12px), `-lg` (16px), `-xl` (24px), `-2xl` (40px), `-3xl` (64px), `-none`; `--blur-*` theme variables change them. Checked against the Tailwind docs, not by building a page. The one Tailwind project I looked at (monday web) is on 4.3.5 and mixes bare and `-sm` names, so read its components before copying.

| Effect | How |
|---|---|
| Border | `border` with the `border-border` token (already set by shadcn components) |
| Shadow | the `shadow-*` utilities, only the levels the project uses; shadcn components set their own (card, popover, dialog); do not add shadows to them in feature code |
| Transparency | color with opacity from a token: `bg-primary/10`, `bg-background/80`; never a literal `rgba` |
| Blur | `backdrop-blur-*` together with a translucent token background (`bg-background/95`), on a sticky bar or overlay only (`layout.md` has the sticky action bar). The blur level is `none` until the design system names one: ask |
| Gradient | `bg-gradient-to-*` with token colors, Customer app and Self-serve only (`ui-design` effects.md) |
| Radius | `rounded-*`, derived from `--radius` (`tokens.md`); change the variable, not each class |
| Hover shadow | `transition-shadow` with `duration-150` and `ease-out` (`motion.md` here) |
| Forced colors | keep a border on every elevated surface; `forced-colors:` variants only when a component needs one |
