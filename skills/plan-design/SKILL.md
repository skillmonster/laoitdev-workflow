---
name: plan-design
description: Plan only the screen and state spec (01-design.md) for a feature, from a brief, a prototype or a Figma frame. Use when design is its own step, a different person's step, or already drawn in Figma. Run before or beside /plan-contract.
---

# Plan: design

Do not write application code. The output is a plan file only. Solo projects may keep using `/plan-contract`, which still plans design and contract together.

Do steps 1 to 3b (including 3a2 to 3a4), 4 and 6 of `/plan-contract` (read `<plugin-root>/skills/plan-contract/SKILL.md`): `AGENTS.md`, `<feature>`, `00-brief.md` with Domain, Motion, Effects and `Project type`, prototype gate, `Resolved stack`. Skip 3c (the Grill is about business rules: it belongs to `/plan-contract`). `ui` must be `yes`; if it is `no`, stop and say the feature has no UI.

**Existing spec.** If `01-design.md` already exists (a person wrote it, or an earlier run), plan no designer task. Write the plan with `Design: supplied` and no designer task: step 1 and the header of step 2 still apply, then go to step 3.

**Figma.** When `feature reference` in `Project type` is a Figma url with a node id, the designer task lists it under `references:` as `url + node id` and the designer reads it with the Figma tools of the host (design context and screenshot of that node). If those tools are missing, the designer lists that under `Open questions` and works from the other references.

1. Resolve the paths of `ui-design` and `ux-heuristics` (plus `frontend-design` and `flutter-app-ui` under the same conditions as `/plan-contract` step 7) with `bash <plugin-root>/tools/resolve-skill.sh <name> <frontend repo folder>`.
2. Write `docs/handoffs/<feature>/plan-design.md` with the header fields `Project`, `Resolved stack`, `Skills loaded`, `Version gaps`, `Design:` (`supplied` or `to write`), then, unless supplied, the designer task block of `/plan-contract` step 7, adding `02-contract.md` to `inputs:` when it already exists (the shared strings of `/plan-contract` step 8 then come from it). Defaults you assumed (prototype verdict, reference) go under `Open questions` as `assumed:`; with `team:`, tag each item with its owner (`team.md` section 5).
3. Run `/review-standards plan` on `plan-design.md`, fix every failed check (1 round), show the plan path with the one-line check result and stop. Ask the user to approve; launch nothing before that.
4. After approval, launch `designer` with the whole task block and the `brief` model (see `/plan-contract` Models). Then run `/review-standards handoff <feature>` on `01-design.md` (supplied or written) and ask the user to approve it. In a project with `team:` the approvals follow `<plugin-root>/skills/agent-workflow/references/team.md` section 2.
