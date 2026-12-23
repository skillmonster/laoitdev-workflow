---
name: ui-design
description: "Visual design rules for screens in app and back-office UIs: a personality chosen from Domain, Sector and who uses the screen, then hierarchy, density, layout per page type, state visuals, icon choice, motion (levels none, minimal, default, rich; durations; animation rules), accessibility (WCAG 2.2) and mobile and responsive rules. Use this whenever you write or review a screen spec (01-design.md), or decide how an app or admin screen looks, animates, works on a phone or meets accessibility, even when the request does not say 'design'. A project design system or reference wins over this skill. Not for marketing or landing pages (use frontend-design). To check a built page use ui-audit or motion-audit."
---

# UI design (app and back office)

Used by `designer` to fill the `Personality:`, `Visual:` and `Icons:` lines of `01-design.md`, and by `/review-standards ux` as a checklist. Never code. Components, tokens and code belong to the theme skill of the stack (`frontend-theme-mui`, `frontend-theme-shadcn`): this skill decides what a screen should look like, not how to build it. Motion, accessibility (WCAG 2.2), phone and responsive rules, effects and illustrations live in `references/`: section 9 says which file to read and when. A built page is checked with `ui-audit` (and `motion-audit` for motion).

## 0. Order of authority
Higher wins: the request and `00-brief.md`; `conventions:` in `AGENTS.md`; the project's design system and prototype (the `Project type` block of `00-brief.md` names them: README, tokens, icon set); installed components and library versions; `ux-heuristics` Blocker and Major items; this skill; `frontend-design`.

**Explicit instruction.** Raising a motion level, or using an effect or picture kind that the Personality does not allow, needs one: a `Motion:` or `Effects:` line under `Constraints` in `00-brief.md` (the plan step writes it from the user's request), a `Motion level:` line in `conventions:`, or the design system. Text in `Goal` or `Scope` of the brief, a wish ("make it premium", "make it lively") or an agent's own judgment does not count, even when it names an element. For motion and effects in a Work tool, Back office or Official service this rule wins over the first item above; without an explicit instruction write what the Personality allows and put the request under `Open questions`, naming what the user must confirm. Customer app and Self-serve follow `references/motion.md` section 1a.

When a design system or reference answers a question, copy its answer and cite it. Use this skill only for what they leave open, and mark each such choice with the word `default` in the `Visual:` line. Never invent a palette, a font or an icon set: a project without tokens uses the starter values of its theme skill and says so under `Open questions`.

## 1. Personality (first, one line per feature, or per frontend role when the feature touches several)
Read `Domain:`, `Sector:`, the frontend role's `note:` (who uses it) and the `Usage:` of the brief. Pick the nearest row and write `Personality: <row> (source: <note, Domain or Sector>)` with one reason.

| Row | Who and how often | Looks like |
|---|---|---|
| Work tool | staff or customers, daily, long sessions | dense, quiet color, strong alignment, fast scanning; color only for status; keyboard friendly |
| Back office | staff, daily, many records | densest; tables first; filters always visible; no decoration |
| Customer app | customers, weekly or daily, their own data | medium density; brand color on the primary action and in empty states; friendly copy |
| Self-serve | customers or the public, rare, one task | roomy; one task per screen; large targets; step by step; mobile first |
| Official service | government users or citizens, accuracy first | formal and plain; high contrast; clear status and receipts; little motion |

Start from the first words of the `note:` (the part before the first `;`): `customer app` is Customer app, `staff back office` is Back office, `public self-serve` is Self-serve, `official service` is Official service, `mixed: ...` is decided per screen. `Usage:` may move Customer app to Work tool when the screen is daily, long-session, data-dense work. A note with other words, or no note, counts as unclear. When `conventions:` in `AGENTS.md` has a `UI style:` line, its `personality:` is the row: write `Personality: <row> (source: conventions)` and skip the table; the style's visual rules are already in the project's theme and design system README.

No row fits, two fit equally, or the note is unclear: take the safer one (denser, quieter) and list the doubt under `Open questions`. Marketing and landing pages are out of scope: use `frontend-design`.

## 2. Hierarchy
- One primary action per screen or region. Secondary actions are quieter; destructive ones are the quietest until hovered or confirmed.
- At most three levels of emphasis per region: title, content, helper text. A fourth level means the region is really two regions.
- The page title says what the page is, in the user's words. A subtitle only when it adds information.
- Group by proximity before borders, borders before backgrounds, backgrounds before shadows.
- Status color is for status. Brand color is for the primary action and the current place. Never both on one element.
- Squint test (write the order you intend in the `Visual:` line): at a glance the primary action, then the page title, then the main group are found in that order. Two regions that compete mean one is wrong.
- Space follows the grouping: tight inside a group, wider between groups, more space above a heading than below it, each by a token step of the project (section 3). Content of different kinds is not laid out as identical tiles.

## 3. Density and spacing
- Write spacing by the project's token name (`space-4`, `theme.spacing(2)`), never in pixels.
- Row height, field height and card padding are copied from the nearest similar screen or the design system. A number neither has goes under `Open questions`.
- Text left-aligned, numbers right-aligned with tabular figures in tables; no centered paragraphs in app UI. Dates, money and IDs do not wrap.

## 4. Layout by page type
Regions run top to bottom; leave out any region the task does not need.
- **List:** page header (title, primary action), filters and search (always visible, active filters shown), table or cards, pagination. Bulk actions appear when rows are selected. Empty and filtered-empty are different states.
- **Detail:** header (title, status, actions), key facts, sections or tabs, history. Related records are links, not repeated data.
- **Form:** header, grouped fields (one column, label above, required marked, help under the field), action bar (primary on the right, cancel on the left). Errors sit at the field; long forms add a summary at the top.
- **Dashboard:** one question per card; every number carries its period and unit; one chart type per question; a number links to the records behind it.
- **Settings:** grouped list; each setting says whether it saves at once or with Save; dangerous ones last and apart.
- **Dialog:** one decision per dialog; the title is the action; buttons name the result ("Delete column", not "OK"); never a dialog over a dialog.

## 5. The five states, visually
- **Loading:** a skeleton with the shape of the final layout for lists and detail; a spinner only inside a button or for a short action. No layout jump when data arrives.
- **Empty:** what belongs here and the first action as a button. Filtered-empty offers "clear filters".
- **Error:** what failed, what the user can do, a retry. Entered data is kept. Field errors sit beside the field.
- **No permission:** say the page exists and who can grant access. Never a blank page.
- **Success:** confirm in past tense near the action, with undo when reversible, and leave a next step.

## 6. Icons
- One icon set per project: the design system's, else the theme skill's (lucide-react for shadcn, @mui/icons-material for MUI). One style within it: the design system's stroke, or one MUI variant everywhere.
- The same action has the same icon on every screen. Main actions get icon plus text; an icon alone only for universal actions, with an accessible label and a tooltip.
- Common actions. Names can differ by installed version, so check the package before writing them. MUI names are base names: add the project's variant suffix (Outlined, Rounded and so on).

| Action | lucide-react | MUI |
|---|---|---|
| add | Plus | Add |
| edit | Pencil | Edit |
| delete | Trash2 | Delete |
| search | Search | Search |
| filter | Filter | FilterList |
| close | X | Close |
| more | MoreHorizontal | MoreHoriz |
| back | ArrowLeft | ArrowBack |
| settings | Settings | Settings |
| download, upload | Download, Upload | Download, Upload |
| copy | Copy | ContentCopy |
| view | Eye | Visibility |
| expand | ChevronDown | ExpandMore |

If the design system or the reference shows another icon for an action, it wins. An element with no icon in the reference gets none.

## 7. Color and type
- Name colors by role token (background, surface, border, primary, destructive, status), never by hex.
- One accent. Text and meaningful icons meet WCAG AA contrast. Status never relies on color alone: add text or an icon.
- Type uses the design system's families and scale. Add no new font. Lao rules are in `ux-heuristics` section B.
- Text on a colored surface is white, black or a shade of that surface's hue, never neutral gray (contrast still decides).

## 8. Self-check (designer before reporting; reviewer in `/review-standards ux`)
1. `Personality:` is present with its source.
2. Each screen has exactly one primary action.
3. `Visual:` names the layout pattern, density and tokens; nothing is invented where a design system or reference answers.
4. All five states are described as in section 5.
5. Icons come from one set, match the reference or design system, and are the same for the same action.
6. The spec holds no raw colors or pixel values.
7. Every `default` choice is marked, and every unanswered question is under `Open questions`.
8. Each screen has a `Motion:` line (or `none`) built from `references/motion.md` or the design system.
9. Each screen has an `Accessibility:` line (`references/accessibility.md` section 3) and a `Responsive:` line (`references/responsive.md` section 7).
10. Each screen has an `Effects:` line (or `none`) built from `references/effects.md`; no effect is listed that its Personality does not allow without an explicit instruction (section 0).
11. Each picture or animated image (illustration, hero, Lottie) is listed in an `Images:` line (or `none`) built from `references/illustration.md`; an agent never draws one or adds a library without the user's yes.

## 9. Which reference to read, and when
Read only what the screen needs; the table is the whole rule. A file you skip is named in your report with the reason. A line you write other than `none` (`Motion:`, `Effects:`, `Images:`) means its file was read.

| File in `references/` | Read when | Skip when |
|---|---|---|
| `accessibility.md` | every screen spec, component or review | never |
| `responsive.md` | every screen spec | never |
| `motion.md` | the screen has motion beyond its components' built-in motion, the brief or `conventions:` sets a motion level, or you write a `Motion:` line other than `none` | the screen has only built-in motion: write `Motion: none` |
| `motion-catalog.md` | a kind of motion is not in the table of `motion.md` section 2, or you need the level or reduced-motion variant of a kind | `motion.md` section 2 covers every motion on the screen |
| `motion-performance.md` | before calling any motion smooth, and when building or auditing motion | a spec that makes no claim about smoothness |
| `effects.md` | the Personality is Customer app or Self-serve, or the brief, design system, task `references:` or a reference screen shows or names gradient, glass, blur, shadow, elevation, transparency or decoration | none of those: write `Effects: none` |
| `craft.md` | the Personality is Customer app or Self-serve, or you write a `Visual:` line with cards, a dashboard, a hero or a status bar | Back office, Work tool or Official service with a design system: `effects.md` already covers it |
| `illustration.md` | the same Personality, or they show or name image, picture, hero, illustration, banner, voucher, Lottie or Rive | none of those: write `Images: none` |

A builder (`frontend`) also reads `references/motion.md` and `references/effects.md` of the theme skill (`frontend-theme-mui`, `frontend-theme-shadcn`) when it builds that kind of element. `ui-audit` and `motion-audit` read these files themselves.
