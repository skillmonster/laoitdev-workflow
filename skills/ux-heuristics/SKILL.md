---
name: ux-heuristics
description: >-
  Nielsen's 10 usability heuristics for Lao + English products, with a government or business layer chosen from the project's Domain. Read before writing or reviewing a screen spec (01-design.md). Checks the written spec; for a finished Figma file use design-audit. Use it whenever a task writes or reviews a screen, form or flow for Lao, government or business users, even when the user says only "check the UX" or "is this screen OK".
---

# UX heuristics (Nielsen) for Lao + English products

Used by `designer` (write the spec) and `/review-standards handoff` (check the spec). Never code. `conventions:` in `AGENTS.md` override this skill. This skill judges the spec text; behavior that needs a running UI or real users goes under `Open questions` as "not checked".

## 0. Pick the layers
1. Read `Domain:` in `AGENTS.md`: `government`, `business` or `mixed`. Apply A, B and C3 always, then C for that domain.
2. No `Domain:` line: infer from `00-brief.md` (who uses it, which ministry or company). Still unclear: put the question under `Open questions`, apply A, B and C3 only. Never guess.
3. `mixed`: name the domain per screen (for example back office = government, public portal = business).
4. `Sector:` in `AGENTS.md` says what kind of business this is (for example ticketing, merchant platform). If this skill's folder has `references/sector-<sector in lowercase with hyphens>.md`, read it and apply its rules as well. If not, use the sector only to make labels and sample data realistic. Never invent sector rules; a missing `Sector:` is not a question.

## A. The 10 heuristics (every project)
Check in `01-design.md`:
1. **System status**: every screen lists the five states of the template (loading, empty, error, no-permission, success); saves, submits and long jobs show progress and a result.
2. **Real-world match**: labels use words users already use (see B and C), not table or field names.
3. **Control and freedom**: reversible actions offer undo or cancel; every flow has a way back; leaving a half-filled form warns instead of losing data.
4. **Consistency**: the same action has the same label and place on every screen; reuse existing components (`Reuses:` paths exist).
5. **Error prevention**: validate before submit, constrain inputs (pickers, masks), confirm destructive or irreversible actions with a summary of what will happen. In forms: no error on a field before the user has finished it; submit stays enabled until a submit is running (pressing it shows what is missing); never block paste; accept the usual ways of writing a value (spaces or dashes in a phone number) and normalize it.
6. **Recognition over recall**: options, selected filters and earlier choices stay visible; nothing to remember across screens.
7. **Flexibility**: a fast path for frequent users (defaults, search, bulk action) without hiding the basic path.
8. **Minimalism**: one main task per screen; nothing shown that the task does not need.
9. **Error recovery**: every error says what happened and what to do, in the user's language; no raw codes or API messages.
10. **Help**: hints at the field, not a separate manual; empty states state the next step.

## B. Language layer (Lao + English, every project)
- Every visible string has an i18n key whose `lo` and `en` text are both in the spec (add the columns to the i18n table); English never falls back to a raw key. User-entered data is shown as entered, not translated.
- The language switch is visible on every screen, including login and error pages; the choice persists.
- **Lao text.** Body line height at least 160% (170% for dense paragraphs), headings at least 135%; Latin-style 110-120% clips stacked vowels and tone marks. Body at 16px or more, 1-2px larger than the Latin size in forms and tables. Use a font with full Lao glyphs (Noto Sans Lao; Phetsarath OT is common in Lao government documents but must be installed or bundled, so the spec names the font and where it comes from). Mixed Lao + Latin + digit lines get one explicit line height.
- **No fixed-height text boxes or one-line truncation** for Lao. Lao has no spaces between words, so say how narrow cells and chips break long strings. Sorting and search must be Lao-aware.
- **Length.** Labels are not sized from English. Each label, button and table header survives a string 40% longer, and a two-line version.
- **Input.** Name and address fields allow Lao and Latin script, with no assumed name order or postal-code format; validation never rejects Lao characters.
- **Dates.** API and storage use ISO (Gregorian). The spec states the display calendar per screen. Buddhist Era = CE + 543. Never show BE and CE on one screen, or in list vs detail of the same record, without a label (a blocker for any form with legal weight). A date picker shows the year system the date uses.
- **Numbers and money.** Arabic or Lao digits per surface by policy, applied everywhere including inputs and exports. Kip: the spec states decimals, symbol position and separator (ask the product owner when unknown); amounts right-aligned with tabular figures.
- Errors, empty states and confirmations exist in both languages. Mock data uses real Lao names, places and organizations, not Latin placeholders.

## C. Domain layer
**government**
- Formal register; terms match the paper forms, laws and official documents users already handle. List official terms you are unsure of under `Open questions` for a native reader to confirm.
- Approval flows show current status, who acted, when, and the next step. Irreversible steps (approve, reject, submit) confirm with a summary; a receipt or reference number follows every submit.
- Official output (print, PDF, document number, signature or stamp area) is designed as a screen, with the real font. Titles, ranks and honorifics get room, not truncation.
- Accuracy over speed: prefer validation and confirmation to shortcuts.

**business**
- Undo beats confirm for reversible actions; confirm only destructive ones.
- Plain, short tone. Steps that take money or personal data show the total, what happens next, and a receipt.

## C2. Usage and roles (every domain, per screen)
- State per screen who uses it and how often, from `00-brief.md` or the request; unknown goes under `Open questions`. The domain does not decide this.
  - Daily use by staff or operators: speed set. Dense tables, bulk actions, keyboard use, saved filters, quick repeat of frequent tasks.
  - Rare or self-serve use (public, customers, merchants): self-explaining set. Plain steps, onboarding and empty states that lead to the first action, mobile first, confirm before money or irreversible steps.
  - One screen used both ways: say which role gets which treatment.
- Roles and permissions, when the feature has different permissions: a table per screen `role | sees the screen | can act | data scope`. A control a role cannot use is hidden or disabled with the reason; the no-permission state says how to ask for access; approval screens show who the item is waiting for; empty states differ by data scope. Where `02-contract.md` states who may call an endpoint, the roles that see its action must match; where it does not, list the gap under `Open questions`.

## C3. Stale data and repeat submits (every domain)
Apply where a screen changes data, or where acting on an old value costs money, a seat or an approval. Elsewhere n/a.
- **Stale data.** Where an old value can mislead (balance, price, stock, seats, approval status), the screen shows when it was last updated and how to reload; a cached value shown while offline or after a failed reload is marked as old.
- **Re-check before acting.** Before pay, book or approve, the value is checked with the server again; if it changed, the screen shows the new value and asks to confirm again.
- **Repeat submit.** While a submit runs, its control shows progress and cannot start a second one. For money, bookings, approvals or new records, the server must also treat a repeat as the same request (for example an idempotency key): a disabled button does not survive a reload or a restart. Where `02-contract.md` does not say so, list the gap under `Open questions`.
- **Unknown result.** After a timeout or a lost connection, do not say it failed: say it is being checked, look up the same request, and give a reference number or a history entry. A retry reuses the same request.
- **Slow or unstable networks.** Entered data survives a failed request; progress is visible.

## D. Output
- Severity (Nielsen 0-4, team words): **Blocker** (4: user cannot finish or read), **Major** (3: friction across a flow), Minor (2), Nit (1). Same issue, same severity.
- `designer`: add `## UX check` to `01-design.md`: the lines `Domain: <government|business|mixed>` and `Sector: <value or none>`, a `Usage:` line per screen (who, how often), the roles table when permissions differ, then a table `heuristic | pass, fail, n/a or open: <question> | screen and element` for A1-A10 (`open` is an item that waits on a user decision, with the same question under Decisions for the user; never `pass` for it), then one line per B, C, C2 or C3 item that applies. Fix every fail before reporting, except a recorded UX deviation (section E). Keep it short: each file stays under about 150 lines. When the spec is split into page files, the whole `## UX check` stays in `01-design.md`.
- Reviewer: report each violation as rule (A#, B, C, C2 or C3 item), file and section, severity, problem, fix. Blockers and majors only. Do not report what `conventions:` or an `Accepted: yes` deviation authorize, except a Blocker, which is always reported.
- Handoff notes for developers when the spec relies on them: `lang="lo"` on Lao blocks, a font stack with the Lao face after the Latin one, long strings allowed to wrap, BE or CE formatting in one place.

## E. When rules conflict
- Order, higher wins: the request and `00-brief.md`; `conventions:` in `AGENTS.md`; the project's design system and prototype; the project's installed components and library versions; this skill (Blocker and Major items); `ui-design` (visual defaults); `frontend-design` (look and feel).
- The agent cannot ask the user, so it neither stops nor changes the project's pattern silently. Write the spec in the existing pattern and record under `Open questions`: `UX deviation: <rule A#, B, C, C2 or C3>, <where>, <why the existing pattern wins>, Accepted: no`. The user sets `Accepted: yes` when approving the handoff.
- Reviewer: skip an `Accepted: yes` deviation; report an `Accepted: no` one only when it is Major or Blocker; always report a Blocker (the user cannot read or finish), accepted or not.
