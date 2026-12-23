# Accessibility (WCAG 2.2, in the spec and in the build)

Read when you write a screen spec, a component, or review either. A design system's own accessibility rules win (section 0 of `SKILL.md`). Criterion numbers, levels and thresholds below were checked against the W3C text of WCAG 2.2 (Recommendation of 12 December 2024). Practice marked `team default` is this team's choice, not a standard.

## 1. How to judge
- **Blocker:** a failure of a Level A or AA criterion below, or of 2.3.3 (Level AAA, adopted by the team as a Blocker). The user cannot use the screen, or cannot know what happened.
- **Major:** a `team default` rule broken. A deviation needs a one-line reason in the spec.
- **Minor** and **Nit** are used as in `ux-heuristics` section D (for example a name that is correct but unclear, or a spec line with the wrong format). Reviewers report Blockers and Majors only.
- **Taste:** not a severity and not judged here.
- A spec cannot prove any of this. A reviewer checks that the spec states it; the running page is checked with `ui-audit`. Anything not run is `not checked`.

## 2. Rules by criterion
| Topic | Criterion | Level | The rule, as applied here |
|---|---|---|---|
| Text alternatives | 1.1.1 Non-text Content | A | An icon-only control or meaningful image has a text name (in `lo` and `en`); a decorative image is hidden from assistive technology. |
| Structure | 1.3.1 Info and Relationships | A | Headings, lists, tables and form labels are real structure, not styled text. Each field has a label tied to it. |
| Color | 1.4.1 Use of Color | A | Status, errors and selection never rely on color alone: add text or an icon. |
| Text contrast | 1.4.3 Contrast (Minimum) | AA | Text 4.5:1; large text (18 pt, or 14 pt bold) 3:1. |
| Component contrast | 1.4.11 Non-text Contrast | AA | Borders of inputs, icons that carry meaning, focus indicators and chart parts 3:1 against what is next to them. |
| Resize | 1.4.4 Resize Text | AA | Works at 200% text size without losing content or function. |
| Reflow | 1.4.10 Reflow | AA | No two-way scrolling at 320 CSS px wide (tables and maps may be an exception). |
| Text spacing | 1.4.12 Text Spacing | AA | Nothing is lost when line height is 1.5x, paragraph spacing 2x, letter spacing 0.12x, word spacing 0.16x. This is why fixed-height text boxes are banned (Lao rules in `ux-heuristics` B). |
| Keyboard | 2.1.1 Keyboard | A | Every action works from the keyboard. Custom controls too. |
| No trap | 2.1.2 No Keyboard Trap | A | Focus can always leave a component by keyboard; a dialog traps focus only while open, and closes with Escape. |
| Moving content | 2.2.2 Pause, Stop, Hide | A | Anything that moves by itself for more than 5 s has pause, stop or hide (carousels: `motion.md` 2c). |
| Flashing | 2.3.1 Three Flashes | A | Nothing flashes more than 3 times in a second. |
| Interaction motion | 2.3.3 Animation from Interactions | AAA | Adopted as Blocker: motion from a user action can be turned off (`prefers-reduced-motion`; `motion.md` rule 5). |
| Skip link | 2.4.1 Bypass Blocks | A | Blocks repeated across pages (header, menu, sidebar) can be skipped: a skip link to the main content, the first stop on Tab. |
| Focus order | 2.4.3 Focus Order | A | Tab order follows reading order; opening a dialog moves focus into it and closing returns it to the trigger. |
| Focus visible | 2.4.7 Focus Visible | AA | A visible focus indicator on every keyboard-operable control. Never `outline: none` without a replacement. |
| Focus not hidden | 2.4.11 Focus Not Obscured (Minimum) | AA | A focused control is not fully covered by a sticky header, bottom bar or toast. Matters on mobile with a fixed bottom navigation. |
| Gestures | 2.5.1 Pointer Gestures | A | Anything done by swipe or multi-finger also works with single taps (carousel arrows). |
| Dragging | 2.5.7 Dragging Movements | AA | Anything done by dragging also works without dragging (reorder with up and down buttons). |
| Target size | 2.5.8 Target Size (Minimum) | AA | Pointer targets at least 24 by 24 CSS px, or enough spacing around smaller ones. `team default`: 44 by 44 for the main controls on touch screens (2.5.5 is the AAA version of this). |
| Consistent help | 3.2.6 Consistent Help | A | Help that repeats across pages (contact details, chat, FAQ link, help bot) keeps the same relative order on every page. |
| Errors | 3.3.1 Error Identification | A | The field in error is named and the error is described in text, beside the field, in both languages. |
| Labels | 3.3.2 Labels or Instructions | A | Every input has a visible label or instruction; placeholder text is not a label. |
| Redundant entry | 3.3.7 Redundant Entry | A | What the user already entered in the same process is filled in or offered to pick, not typed again. Except when re-entry is essential, needed for security, or the old value is no longer valid. |
| Sign-in | 3.3.8 Accessible Authentication (Minimum) | AA | No puzzle or memory test is the only way in: allow paste into password fields and password managers. |
| Name, role, value | 4.1.2 Name, Role, Value | A | A custom control exposes a name and role, and its state (selected, expanded, pressed, busy). Use the native element or the library component first. |
| Status messages | 4.1.3 Status Messages | AA | A toast, count change or "added to cart" is announced without moving focus (live region). |

## 3. In the spec
Per screen add one line: `- Accessibility: <controls with a name that is not their visible text, focus path through the screen, where focus goes when an overlay opens and closes, which statuses are announced>`. A bare "accessible" is not evidence. The spec lists any criterion above it knowingly breaks as a deviation under `Open questions`.

## 4. In the build
- Native element first (`button`, `a`, `input`, `label`); the library's component second; ARIA only to fill a gap those leave. ARIA that contradicts the element makes it worse.
- Icon-only buttons get an accessible name from the same i18n key as their tooltip.
- Keep the focus ring of the design system or theme; restyle it, do not remove it.
- Toasts and live counters use a polite live region.

## 5. What this file cannot settle
Whether a screen reader reads Lao text and the real page correctly depends on the reader and the device: test with one on a real device and write the result, or `not checked`. Automated checks find only part of the failures.
