# Contract delta: a rule changes after the plans exist

Read this only when a business rule, endpoint or screen changes after `02-contract.md` was approved. Do not reopen the whole handoff.

1. Write the change under `Constraints` in `00-brief.md` as `Rule:` lines with the reason. For money, permission or state the user confirms it in their own words (see `grill.md`).
2. Re-run `contract` with the change, then `designer` if a screen is affected, in that order and with the new text quoted in both prompts. Each edits only the endpoints or screens the change touches. Both files go back to `status: draft`.
3. Run `/review-standards handoff <feature>` and tell the reviewer which sections changed, so it checks those and their cross-checks only. The user approves both files again.
4. The existing `plan-be*.md` and `plan-fe*.md` keep their tasks and numbers. Add new tasks at the end, in the next parts if needed. A finished task the change re-opens becomes a new task with `review: yes`. Record each added task and its reason in `plan-notes.md`.
5. Run `/review-standards plan` on the added tasks only. The user approves the addition in a later message; agents run only after that.
