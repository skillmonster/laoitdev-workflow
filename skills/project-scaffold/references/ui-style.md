# UI style: pick the project's look once

Read this only for Q8 of `project-scaffold` (a frontend role is being scaffolded). It turns `Domain:`, `Sector:` and the role's `note:` into one `UI style:` line for `AGENTS.md`, which FE-2 builds into the theme and `docs/design-system/README.md`. Existing projects are not restyled by this file: a restyle is a feature the user plans, with `frontend-design` when the screens are brand-facing.

## 1. Decision table

Take the first row that fits; the `note:` of the role (who uses it) decides before `Sector:`.

| Who and what (Domain, Sector, note) | Style | Personality (`ui-design` §1) | FE-2 sets |
|---|---|---|---|
| government; official service, registry, permits, citizen or officer portal | **Minimal + Flat** | Official service | one primary (the ministry's color or the starter primary), status colors with text or icon, radius 4 px, no elevation (borders divide), light only, motion `none`, print and document screens first-class, text 16 px or more |
| business; staff tool or back office (clinic, inventory, ERP, admin, loyalty back office) on MUI | **Material** | Back office (many records, tables first) or Work tool (daily tasks) | Material elevation levels as MUI ships them, radius 4–8 px, dense tables (`size="small"`), one accent, dark mode `no` unless staff work in dim rooms (ask), motion `minimal` |
| the same, on shadcn | **Flat + Minimal** | Back office or Work tool | borders over shadows, radius 6–8 px, dense tables, one accent, dark mode `yes` only when asked, motion `minimal` |
| business; customer app or public self-serve (loyalty member app, booking, ordering) | **Flat with brand color** | Customer app or Self-serve | brand primary on the primary action and in empty states, radius 12 px or more, roomier spacing, large targets, mobile first, dark mode `yes` when the brand ships it, motion `default` |
| a dashboard, KPI or overview page inside any row above | **Bento grid** for that page type only | the row's Personality | modular cards of two sizes on the theme's grid; the rest of the app keeps its row |
| marketing site, landing page, campaign | out of scope here | n/a | `frontend-design` plans it as a feature |

`mixed` Domain: the row of the main role; a public screen inside a staff app takes the Self-serve row per screen, as `ui-design` §1 already allows.

## 2. Styles the table never picks

Named here so the choice is deliberate when a brief asks for one of them. Each is pickable only when the user names it in the brief; the reason stays in `plan-notes.md`.

| Style | Why not by default |
|---|---|
| Neumorphism (soft UI) | low-contrast shadows on matching backgrounds fail WCAG AA text and control contrast; state is invisible |
| Glassmorphism, Liquid Glass | background blur costs frames on the low-end Android phones these apps run on; text over blurred content loses contrast |
| Claymorphism, Skeuomorphism | playful or imitative register; wrong for staff and official tools; heavy assets |
| Brutalism, Neubrutalism | raw layouts and clashing colors cost reading speed in long sessions; sharp borders and bold type fight the Lao type rule (16 px or more, line height 160%) |
| Maximalism | dense visuals compete with dense data; no room for a second accent in a status-color system |
| Retro, Y2K, vaporwave, pixel, cyberpunk, spatial UI | brand identity choices, not product defaults |
| Motion-driven UI | motion stays a level (`none`, `minimal`, `default`, `rich`) decided per screen in `ui-design`; a brand may raise it, a style line does not |
| Dark mode as the style | dark is a theme mode (`dark mode: yes | no` in the line), not a look; staff tools default to light, customer apps follow the brand |

## 3. The line and the README

`AGENTS.md`, under `conventions:`:

```
UI style: <Material | Flat + Minimal | Minimal + Flat | Flat with brand color>; personality: <row>; brand: <#hex | starter>; dark mode: <yes | no>
```

`docs/design-system/README.md` (FE-2 writes it, about 30 lines, from this file's row and the theme it built): the line above; the palette as token names with values (primary, primary dark, destructive, success, warning, error, background, surface, divider, text primary, text secondary; dark values only when `dark mode: yes`); type (family, scale, Lao body 16 px or more with line height 160%); radius; elevation rule; density rule (table size, field size); motion level; icon set (the one the theme skill names) and the status icons; the five states' look in one line each. No component code: the README states rules, the theme file holds values. The designer reads it in full and the frontend agent its visual sections, through the `Design:` line of `AGENTS.md` and the `Project type` block of each brief.

Sources for the style names: uistyleguide.com (live demos), IxDF "Top 10 UI trends", Figma "Web design trends"; the accessibility reasons come from `ui-design/references/accessibility.md` and `ux-heuristics` section B.
