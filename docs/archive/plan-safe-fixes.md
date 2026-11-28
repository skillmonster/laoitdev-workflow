# Plan: safe fixes from the dental-clinic test (wave 1)

Status: approved by the user on 2026-11-27 with the split threshold 12; applied the same day (see the last section). No git.
Source: `laoitdev-workflow-test-findings.md` (items 1 to 45), from one run on one stack (Go + MySQL, then React). Item numbers below point to it.

## Rule for this wave

Edit only files the running test session has already finished reading (planning phase is over; plans 01, 02, plan-be, plan-fe exist). Everything an agent, a reviewer or `resolve-skill.sh` still reads is wave 2.
New text goes to files read on demand (`references/`), not to files loaded every session. One exception, below, costs about 25 tokens always-on.
Every edit is logged with its time at the bottom, so the test run can be split into before and after.

## Edits

| # | File | Change | Items |
|---|---|---|---|
| 1 | `skills/plan-contract/references/grill.md` step 3 | Replace "a bare ok does not count" by one rule: for a `(guess)` about money, permission or state, the user answers each question; "ok Q2, Q4" (naming the numbers) or own words count, a bare "ok" or "follow the recommendations" does not. The same holds for a later short reply to a numbered list: it counts only for the numbers it names. | 1, 31 |
| 2 | same file, "Edge scenarios" bullet | Add two checks: (a) for each state change, what can still happen to the thing after the other actions (a bill, a payment, a cancel) have happened, so no state is a dead end; (b) for each approve, decline or confirm action, whether the request carries what the decider reviewed (percent, amount, version). | 21, 26, 40 |
| 3 | `skills/plan-contract/SKILL.md` step 3c, end of (a) | Count the endpoints. More than 12: propose splitting into features, each with its own `docs/handoffs/<feature>/` folder, ask once, record the answer under `Scope`. (12 is my proposal, see Decisions.) | 7, 9, 25 |
| 4 | same, step 4 | Write the user's answer (`UI`, `Logic` or `Skip`) under `Prototype verdict` in the brief. | 6 |
| 5 | same, step 8 | Replace "(they are independent)": both prompts quote the same exact texts (field names, status names, error messages, codes); both prompts say "only the user closes an Open question; list your own guess as `assumed:`". After a later rule change, re-run contract first and give its new text to the designer. | 4, 11, 41 |
| 6 | `skills/review-standards/modes/handoff.md` | (b) `Reuses:` paths are checked only when the frontend repo already has source; say so otherwise. Step 3: a finding that is a product decision goes to the user as an `Open questions` entry `(from review)`, never into the writing agent's prompt. | 11, 12 |
| 7 | new `skills/plan-contract/references/delta.md` (about 12 lines) + one clause in `skills/agent-workflow/SKILL.md` line 25 ("...then get approval again. A rule changed after plans exist: read `<plugin-root>/skills/plan-contract/references/delta.md`.") | The contract delta flow: record the change in the brief; user's own words for money, permission, state; re-run contract (then designer) on the touched endpoints and screens only; set both back to `draft`; run handoff review on the changed parts and their cross-checks; user re-approves; plans get new tasks at the end (next numbers, no renumbering, finished tasks that are re-opened become new tasks with `review: yes`), reviewed and approved as an addition. | 3, 27 |
| 8 | `skills/plan-be`, `plan-fe`, `plan-mobile` `SKILL.md`, "Merge small tasks" sentence | Replace "(about 55K tokens of context plus the skills it reads)" by "(context plus the skills it reads; one test run measured 100K to 290K tokens per backend task)". | 25 |
| 9 | same three files, plan header and approval step | New header field `Estimate: <tasks> x 100K-290K tokens (one test run), plus about 170K per review: yes task`; the step that shows the plan path shows the estimate too. Update the figures after we measure. | 25 |
| 10 | `plan-be` and `plan-fe` caps; `skills/review-standards/modes/plan.md` check 7 | A routes file, or an index or barrel file that only gets one wiring or export line, does not count toward "existing files modified". In the `plan-be` "separate first task" list, say a shared error kind or response helper is one such helper. Fix the double comma in the `plan-be` merge sentence. | 7, 36 |
| 11 | `plan-be`, `plan-fe`, `plan-mobile` (check the exact sentence in `plan-mobile` first) | New header field `Invariants:` (at most 10 lines: lock order, who logs after a transaction, a helper every task must use). The step after approval, which already reads `Execution`, `Parallel`, `Baseline` with `rg`, also reads `Invariants` and appends it to every task prompt. | 23, 29, 45 |
| 12 | `plan-be` task format; `modes/plan.md` | New optional task field `owed:` on the task that creates a state: `task N: <guard that task must add>`. Plan review checks that task N's `done-when` names it. Lets the reviewer of the early task see that the guard is planned. | 35 |

## Token effect (estimated by character count, not measured)

- Always-on: about +25 tokens (edit 7, one clause in `agent-workflow`). The hook text and skill descriptions are untouched.
- On invoke: `grill.md` about +120, `plan-contract` about +200, each plan skill about +150 to 250 (edits 8 to 12, partly offset by the removed 55K clause). `delta.md` is new but read only on a rule change.
- These edits do not cut tokens by themselves. The saving is expected from edit 3 (fewer tasks), edits 11 and 12 (no hand-copied prompts, fewer fix rounds) and edit 7 (no full reopen). That saving is a hypothesis until the next run is measured.

## Not in wave 1, and why

- Item 5 (`note:` prefix match): the wording is copied in `plan-contract`, `handoff.md` and `agents-src/designer.md`. Changing two of three leaves them disagreeing; all three go in wave 2.
- Agent and reviewer files (`agents-src/backend.md`, `frontend.md`, `designer.md`, `contract.md`, `modes/code.md`, `review-standards/SKILL.md`), stack skills, `tools/resolve-skill.sh`: still read by the running test. Wave 2 covers items 10, 15, 16, 17, 19, 24, 28 (three-bucket review output), 34, 38, 42, 43.
- Item 15 needs a reproduction before any fix (`resolve-skill.sh` run from `backend/`).
- Items needing your decision, see below. Observations only (13, 14, 22, 30, 32, 33, 37) and `plan-fe` item 8 need a closer look at the frontend run, so they are left out.

## Decisions for you (nothing blocks wave 1 except the first)

1. **Split threshold** in edit 3: 12 endpoints (proposed; the test feature had 25 and produced 28 tasks), or another number.
2. Policy for agents running throwaway database containers, and a per-task `probe:` field (items 18, 37, 44). Wave 2.
3. Whether money tasks of the same endpoint family may be merged under one review (item 7). Wave 2.
4. Where a review finding that needs a contract change goes (item 20). Wave 2, together with the three-bucket output.

## Checks after the edits

1. `bash tools/check-plugin.sh` and `claude plugin validate .` pass.
2. `rg -n "55K" skills` finds nothing; `rg -n "does not start with" skills` still shows only the item-5 wording, untouched.
3. Re-read each edited paragraph once for contradictions with its neighbours (for example `grill.md` against `plan-be` step 5a and `plan-contract` step 3c, which repeat the "ok" wording).
4. The per-skill sizes from `claude plugin details` (before: plan-be ~3.2k, plan-fe ~4.2k, plan-contract ~3.4k, agent-workflow ~1.7k) compared after.
5. Not checked by these steps: that a model follows the new rules. That needs a new run.

## Applied (filled in during the work)

All edits were made between 2026-11-27 00:35 and 00:36 (local time; I only read the clock at 00:35:19 before and 00:36:11 after, so no per-file time). The dental-clinic test session was idle at the time (waiting on backend task 20 review), so a later read of any of these files by it saw the new text.

| File | Edit # |
|---|---|
| `skills/plan-contract/references/grill.md` | 1, 2 |
| `skills/plan-contract/SKILL.md` | 3, 4, 5 |
| `skills/review-standards/modes/handoff.md` | 6 |
| `skills/plan-contract/references/delta.md` (new), `skills/agent-workflow/SKILL.md` | 7 |
| `skills/plan-be/SKILL.md`, `plan-fe/SKILL.md`, `plan-mobile/SKILL.md` | 8, 9, 11; 10 for be and fe; 12 for be |
| `skills/review-standards/modes/plan.md` | 10, 12 |

Size change in characters: plan-be 13,051 to 13,674; plan-fe 17,158 to 17,630; plan-contract 13,683 to 14,303; agent-workflow 7,081 to 7,178; `delta.md` new 1,187.
Checks run: `bash tools/check-plugin.sh` passed (61 skills); `claude plugin validate .` passed with the known warnings; `rg "55K" skills` finds nothing. Not run: the per-skill sizes from `claude plugin details`, and any model run with the new text.

## Amended 2026-11-27 00:51 (user decision)

Edit 9 (the `Estimate:` header field and showing it at approval) is removed from `plan-be`, `plan-fe` and `plan-mobile`: the user does not need to see it, and its "100K to 290K per task" figure was the end-of-task context size, not usage (transcript measurement, see `docs/hosts.md`). Edit 8's wording now reads "about 60K tokens of context at the start, plus the skills it reads" (measured start context 60K). The merge-rule limit discussed afterwards is not applied; no decision yet.
