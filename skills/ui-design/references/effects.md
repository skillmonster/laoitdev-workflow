# Effects (still visuals: shadow, blur, gradient, transparency, corners)

Read when a screen spec uses a shadow, blur, gradient, transparency or any decoration, or when you write an `Effects:` line. An effect is how an element looks at one moment; an animation is it changing over time (`motion.md`). When an effect changes over time, `motion.md` rule 1 applies to the change. A design system's own effect rules win (section 0 of `SKILL.md`). How to build each effect belongs to the theme skill of the stack (`references/effects.md` there).

Source labels as in `motion-catalog.md`: `G` general practice, not verified; `none` no rule yet (ask the user, never invent a value). Limits per Personality are this team's starting choices, not standards.

## 1. How to judge
- **Blocker:** an effect makes text or a meaningful control fail contrast (WCAG 1.4.3 text, 1.4.11 components; `accessibility.md`), or hides content that cannot be reached another way.
- **Major:** an effect not allowed for the Personality (table below) with no explicit instruction (`SKILL.md` section 0; a reason alone is not enough); a raw value (hex, pixel, blur radius) in the spec instead of a token name.
- **Minor, Nit:** as in `ux-heuristics` section D. Taste is not judged.

## 2. Kinds
| Kind | Use when | Back office, Work tool, Official service | Customer app, Self-serve | Source |
|---|---|---|---|---|
| Border | separate a card or region | the default way to separate | allowed | G |
| Shadow (elevation) | an element floats above the page | only for layers that float: menu, popover, dialog, toast, sticky bar. Cards use a border | low level on cards; higher for floating layers; at most three levels per product | G; number of levels `none` |
| Transparency | a quiet status tint, a disabled state | status tint and disabled only | the same, plus overlays (scrim) | G |
| Blur (backdrop) | a sticky bar or overlay over scrolling content | not used | allowed on sticky bars and overlays only, with an opaque-enough background that text keeps its contrast | G |
| Gradient | a brand moment | not used | on one brand surface at most; never behind body text | none |
| Decoration (background shapes, patterns) | a brand or marketing surface | not used | one per screen at most, outside the content area | none |
| Corner radius | all components | the project's single radius token | the same token system; no mixing within a page | G |

Elements with no row in the design system or the table use none.

## 3. Rules
1. Name effects by token or role (`elevation-1`, `scrim`, `radius-md`), never by value.
2. Text over a gradient, an image or a blur must pass contrast at the worst point behind it, not at the average.
3. A shadow never carries meaning alone (a selected row is not shown only by a shadow): add a border, color or icon.
4. Heavy effects cost drawing time even when nothing moves: backdrop blur, large soft shadows, many overlapping translucent layers. Use them on few elements and check on a throttled phone with `motion-performance.md` section on frame gaps; `not measured` when not run. The numbers that would make this a rule are `none`.
5. Do not animate blur radius or gradient stops; a shadow may change on hover and focus (`motion.md` rule 1).
6. Print, high contrast and forced-colors modes drop shadows and transparency: the element must still be separable by its border.

## 4. In the spec
Per screen: `- Effects: <element -> kind, token>, ...` or `none`. Mark choices that come from this file, not from a design system, with the word `default`. A kind not allowed for the Personality needs `raised: <reason>` and an explicit instruction (`SKILL.md` section 0: an `Effects:` line under `Constraints`, `conventions:` or the design system); a wish in `Goal` is not one, so write `none` and put the question under `Open questions`.
