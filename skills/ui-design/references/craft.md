# Craft (patterns an app screen should not default to)

Read when you write a `Visual:` line for a Customer app or Self-serve screen, or when `ui-audit` step 9 reports a hit. These are patterns, not taste: a hit is a listed pattern found in the spec or the page. A design system's own rules win (`SKILL.md` section 0), and every item is a `default` (source `G`, general practice, not verified).

## 1. Refuse list (app screens)
In a spec, a screen that uses one of these needs `raised: <reason>` in its `Visual:` line. Back office, Work tool and Official service already refuse most of them through `effects.md`.
- A grid of three or more cards of the same size, each with an icon, a heading and one line. Use a list or table, or let size follow importance.
- A card inside a card. Use spacing or a divider for the inner group.
- Big number + small label + trend arrow as the whole dashboard. Each number keeps its period, unit and link to its records (`SKILL.md` section 4, Dashboard).
- A one-sided colored bar (border or inset shadow) on a rounded box. Use a full border, a tint, or icon plus text.
- A small label above a heading (eyebrow), or section numbers (01, 02), unless the numbers are a real sequence.
- Gradient text.
- Emoji or Unicode symbols used as icons (`SKILL.md` section 6).
- Sparklines, progress rings or soft-shadow boxes standing in for content that does not exist.
- A modal for a task that needs no interruption. A confirmation of a destructive action is a fair modal.
- Monospace used only to look technical. Use it for code, IDs and tabular figures.

## 2. Where this is checked
A built page is checked by `ui-audit` step 9 and reported as `Craft:` rows. Craft never counts toward pass or fail, never blocks, and is not a severity tier. It is not in `/review-standards`.
`frontend-design` has its own ban list for marketing and brand pages; this file is for app screens.
