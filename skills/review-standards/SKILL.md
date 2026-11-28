---
name: review-standards
description: Independent read-only review in a fresh context. Modes - profile (AGENTS.md), plan (a plan-*.md file), handoff (01-design.md and 02-contract.md), code (the changes of one task or a whole plan), ux (UX heuristics of a spec or built screens, on request). Called automatically by the plan commands and the orchestrator; the user can also run it directly.
---

# Review standards (read-only)

Usage: `/review-standards [profile|plan|handoff|code] [<feature>] [<task title>]`, or `/review-standards ux [<feature>] [spec|code|<paths>]`. With no mode, run `code` over the whole current diff.

Make no edits and run no git command that changes anything. Read-only git (`git status`, `git diff`) is allowed. The reviewer never fixes anything. Fixes are made by the agent or command that wrote the output, or by the user.

**Fix loop (all modes).** If a review reports violations, the writer fixes them (1 round). The re-check is not a new full review: read only the reported file:line spots and confirm each is fixed, yourself, without a new sub-agent. If any violation remains, stop, show the open violations and let the user decide. Never loop silently.

Every review report states `Mode`, `Checked`, `Not checked`, and the violations, sorted into three buckets: `fix` (the writer fixes it), `decision` (the user decides: a rule, a limit, a contract change) and `note`. A finding that is only a missing line in an endpoint's Errors list is a `decision` item that quotes the exact line to add; once the user approves it, the orchestrator adds that line to `02-contract.md` without a contract agent run. Say "no violations found" only for rules actually checked.

## Speed rules (every sub-agent review: handoff and code)

A review must be a bounded check, not an exploration. Put these in the reviewer's prompt:
1. **Pass the material inline.** The orchestrator pastes the diff (or file contents), the task block and the `conventions:` lines into the prompt. For a scaffold task or a whole-plan review it passes the file paths instead, and the reviewer reads and searches them itself. The reviewer does not run git. Running `verify:` again, or a throwaway check of a library's real behaviour (a small module that probes the framework's query binding, or the browser pane for a rule that depends on the browser: which header characters it rejects, where focus lands), is allowed as evidence for a finding: in the dry-runs three real findings came only from that.
2. **Read only what is named.** For `code`, only the skills in the task's `skills:` (the whole plan's union for the final review; `code` also reads `ponytail-review`, sections 2 and 3 only), and only the sections that apply to the changed files. Read a `references/` file only when a violation depends on it. At most about 15 reads of code files per 1,000 changed lines; the listed skills are read on top of that, every one of them, and the report names any listed skill it did not read.
3. **Violations only.** Report blockers and majors (contract mismatch, missing state, layer-boundary smell, missing validation, duplicated helper, wrong status code, security, a broken `tests:` promise). Leave out style nits and praise. At most 10 items, each in one line: rule, file:line, problem, fix.
4. **No second opinion on settled things.** Do not report what `conventions:`, installed versions, an `Accepted: yes` deviation, or a documented baseline failure already authorize. A deviation already recorded in a done file with `Accepted: no` is listed once as one `open deviation` line, never as a finding.
5. **Parallel when independent.** Backend and frontend reviews of one plan, or per-task reviews of different repos, launch in the same step.
6. **Model.** Use `models.review` from `AGENTS.md`; missing or `inherit` means pass no `model`. A cheaper, faster model is fine for these bounded checks, but only when the user names it there.

## Modes

Read only the file of the mode you run (resolve skills with `bash <plugin-root>/tools/resolve-skill.sh`), nothing else from this folder:
- `profile`: `<plugin-root>/skills/review-standards/modes/profile.md` (no sub-agent; mechanical checks)
- `plan`: `<plugin-root>/skills/review-standards/modes/plan.md` (no sub-agent; mechanical checks)
- `handoff`: `<plugin-root>/skills/review-standards/modes/handoff.md` (fresh sub-agent)
- `code`: `<plugin-root>/skills/review-standards/modes/code.md` (fresh sub-agent)
- `ux`: `<plugin-root>/skills/review-standards/modes/ux.md` (fresh sub-agent, on request)
