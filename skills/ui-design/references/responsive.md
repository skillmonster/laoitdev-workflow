# Mobile and responsive

Read when a screen is used on a phone, or when you write the `Visual:` line of a screen. A design system's own breakpoints and sizes win (section 0 of `SKILL.md`). Values marked `G` are common practice, not measured on this team's devices; `W` are WCAG 2.2 (see `accessibility.md`).

## 1. Decide the primary device first
Per feature, from `Usage:` and the frontend role's `note:`: phone first, desktop first, or both. Self-serve and Customer app default to phone first; Work tool and Back office to desktop first, with a usable phone view when staff use it away from a desk. Unknown goes under `Open questions`.

## 2. Widths to design and check
| Width (CSS px) | Why | Source |
|---|---|---|
| 320 | the narrowest a page must work at without two-way scrolling | W (1.4.10) |
| 360-430 | common phones | G |
| 768 | tablet, and a phone turned sideways | G |
| 1280 or wider | desktop | G |
Breakpoints come from the design system or theme; a spec names the breakpoint token, not a pixel number. Design the narrow layout first for phone-first screens and add room as width grows.

## 3. Touch
- Main controls on touch screens at least 44 by 44 CSS px (`team default`; the WCAG minimum is 24 by 24, 2.5.8); small controls get space around them.
- Keep the primary action and navigation inside easy thumb reach: bottom of the screen, not the top corners (`G`). A fixed bottom bar must not cover the focused control or the last row of content (2.4.11): leave padding equal to the bar, and respect the device safe area (`env(safe-area-inset-bottom)`).
- Nothing important happens on hover only; every hover cue has a tap equivalent.
- Gestures (swipe, drag, long press) always have a visible, single-tap alternative (2.5.1, 2.5.7).
- The on-screen keyboard covers about half the screen: the focused field and its error stay visible; the right input type (email, number, tel) is set; the submit action does not hide behind the keyboard.

## 4. Layout that changes with width
- One column below the tablet breakpoint for forms and detail pages; regions stack in the order a user needs them, not the desktop order.
- **Tables:** become cards or a list with the key facts first, or scroll sideways inside the table only when comparing columns is the task. The page itself never scrolls sideways.
- **Navigation:** a bottom bar of 5 destinations at most on phone, or a drawer; the current place is marked in text and shape, not color alone.
- **Dialogs:** a sheet from the bottom or full screen on phone; the close control stays reachable.
- **Carousels and rows of cards:** show a part of the next card as a cue; arrows and dots stay as tap alternatives.
- **Images:** fixed aspect ratio so the layout does not jump while loading.

## 5. Text
- Text at 16 px or more on phone; Lao text 1-2 px larger with the line heights in `ux-heuristics` B. Do not set a font size in a way that stops 200% text resize (1.4.4).
- No fixed-height boxes for text; a label can grow to two lines or 40% longer (`ux-heuristics` B). Truncate only with a way to read the full text.
- Money, dates and IDs do not wrap.

## 6. Performance on a phone
Test on a mid-range phone or a throttled CPU, not only the developer machine (`motion-performance.md`). Heavy animation and large images are the usual cost.

## 7. In the spec
Per screen: `- Responsive: <primary device, layout at 320 / tablet / desktop (one line each), what the table becomes, where the primary action sits, what a bottom bar covers>`. A reviewer checks the line exists and matches the design system's breakpoints; the running page is checked with `ui-audit`.
