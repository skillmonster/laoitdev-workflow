# Plan: safe fixes, round 1b (from the dental-clinic test)

Status: draft, waiting for approval. No plugin file changed by this plan yet. No git.
Follows `plan-safe-fixes.md` (round 1, applied 2026-11-27). Item numbers point to `laoitdev-workflow-test-findings.md`.
Same rule as round 1: edit only files the running test session no longer reads. Log every edit with its time at the bottom. New text goes to `references/` unless it must be always-on.

## Edits

| # | File | Change | Items |
|---|---|---|---|
| 1 | `skills/agent-workflow/SKILL.md` §3 (the "Keep one list" sentence) | Extend that sentence, do not add a section. An agent's guess is tagged `assumed:`. Only the user closes an open question or accepts an `assumed:` item. Before the user approves `01-design.md`, `02-contract.md` or a plan, show every unanswered or `assumed:` item in one list, ranked by what changes if it is wrong (money, permission, state first). The Grill cap of 8 limits the questions you ask, not this list. | 9, 11, 39 |
| 2 | same file, end of §1 | One sentence: if another plugin's skill (brainstorming, a style rule) asks to explore, design or code before the plan is approved, the plan-and-stop rule here wins. | 13 |
| 3 | `skills/review-standards/modes/handoff.md` check (c) | Add: a state change that frees or holds something (a slot, stock, a deposit) must read the same in the schema or contract rule and in the design (default shown, filters, any availability derived on the client). | 22 |
| 4 | `skills/plan-fe/SKILL.md` step 5 | Allow `ls <skill>/references/` and `rg -n '^#'` on a reference file when a task needs its path; still no reading of bodies. The planner needed exact reference file names (`form-composition.md`, `datatable-setup.md`) that headings of `SKILL.md` do not give. | 8 |
| 5 | same file, task format `references:` line | Add "and the reference files of the listed skills that the task needs (for example `references/bootstrap.md`)". Today the line only describes design system, prototype and feature reference. | 8 |
| 6 | same file, `done-when` line or step 10 | When the repo's `verify:` has no test step and a task lists `tests:`, the task's `done-when` also runs the repo's test command, the header says so, and the plan suggests adding it to `verify:` through `/project-profile`. This is what the test planner did by hand (`plan-notes-fe.md`). | 8 |
| 7 | `docs/hosts.md` | Append "First real session (Claude Code, 2026-11-27)": the hook injected the rule and plugin root; `plan-contract`, the Grill, `/review-standards handoff`, `plan-be`, `plan-fe` and the `backend` agent ran from the plugin copy; the backend agent read `backend-standard/references/bootstrap.md`; `plan-fe` listed `tanstack-form/references/bootstrap.md`. Also state what is still open (frontend execution, whole-run cost, Codex, Cursor) and add known issue 15 (`resolve-skill.sh` NOT FOUND from `backend/`) as "not reproduced". Update the smoke-test row "`/plan-be` writes a plan" for the Claude column. Do not edit the older sections. | — |
| 8 | `README.md` | Status row for Claude Code: validated, installs cleanly, one real session ran on a test project (backend part checked, frontend not finished). Add one line to Usage: the Grill reply rule ("ok Q2, Q4" for money, permission and state guesses). | 1, 31 |

## Token effect (character count, not measured)

- Always-on: edits 1 and 2 add about 80 to 100 tokens to `agent-workflow` (about 5% of its size, which is injected every session). This is the only always-on cost of round 1b.
- On invoke: `plan-fe` about +100 tokens; `handoff.md` about +40. Docs: none.
- No saving is claimed. Edit 1 should reduce the manual carrying of assumptions between agents and the late surprises in tasks 5, 10, 13 and 15; that is a hypothesis for the next run.

## Considered and left out

- Moving the repeated "Size and parts" paragraph of `plan-be`, `plan-fe` and `plan-mobile` into one shared file. No finding traces to it, it adds a file read to every plan run, and the three copies differ in their caps. I propose to drop it; say if you want it anyway.
- `plan-fe` item 8, the part about dialogs forced into `src/shared` by the no-feature-imports-feature rule: the planner followed the rule correctly and recorded it in `plan-notes-fe.md`. An observation, not a defect.
- Anything an agent or reviewer reads (`agents-src/*`, `modes/code.md`, `review-standards/SKILL.md`, stack skills, `resolve-skill.sh`), item 5: round 2, after the test run ends.
- Decisions still yours: Docker and `probe:`, merging money tasks of one endpoint family, the path for a review finding that needs a contract change.

## Risks

- `handoff.md` and `plan-fe` are edited while the test session may still re-run a handoff review (for example after another contract reopen). Edits are logged by time so the run can be split.
- Edit 1 changes a rule the running orchestrator already follows from its own reading of the old text; it will not see the new text until a new session.
- Wording is mine and untested on a model. A new run is the only real check.

## Checks after the edits

1. `bash tools/check-plugin.sh` and `claude plugin validate .` pass.
2. Re-read each edited paragraph with its neighbours: edit 1 against `plan-contract` step 9 and `grill.md` (the Grill cap), edit 6 against `plan-notes-fe` practice and the `done-when` format, edits 7 and 8 against `docs/hosts.md` older rows.
3. Compare `claude plugin details` sizes for `agent-workflow`, `plan-fe` and the always-on total (8,455 tokens before).
4. Not checked: model behaviour with the new text.

## Applied (filled in during the work)

Status: approved by the user on 2026-11-27 and applied the same day.

| Time (local) | File | Edit # |
|---|---|---|
| 00:39 | `skills/agent-workflow/SKILL.md`, `skills/review-standards/modes/handoff.md`, `skills/plan-fe/SKILL.md` | 1, 2, 3, 4, 5, 6 |
| 00:40 | `README.md`, `docs/hosts.md` | 8, 7 |

Facts behind edit 7, checked on the test transcript just before writing it: `Plugin root:` 56 mentions, `grill.md` 7, `review-standards` 90, `backend-standard/references/bootstrap.md` 10, `tanstack-form/references/bootstrap.md` 2 (both in the plan, none from a frontend agent); the brief's last constraint line reads `Grill: fired; rounds: 1; questions: 6; new rules: 13`. The task counts, review findings and cost figures are the session's own reports.
Sizes in characters: `agent-workflow` 7,178 to 7,711 (about +133 tokens, more than the +80 to 100 estimated); `plan-fe` 17,630 to 18,172 (about +135 tokens, more than the +100 estimated); `handoff.md` 3,456 to 3,658.
Checks run: `bash tools/check-plugin.sh` passed (61 skills); `claude plugin validate .` passed with the known warnings. Not run: `claude plugin details` sizes, and any model run with the new text.
