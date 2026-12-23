# Team mode

Read this only when `AGENTS.md` has a `team:` block. Without it nothing here applies and the solo rules in `SKILL.md` stay exactly as they are.

## 1. The `team:` block
```
team:
  design:   { owner: <name>, approves: [01-design.md] }
  backend:  { owner: <name>, approves: [02-contract.md] }
  frontend: { owner: <name>, approves: [02-contract.md] }   # one key per frontend role
  mobile:   { owner: <name>, approves: [02-contract.md] }
```
A key is a role, `owner` is the person (or handle) who runs that role's plans, `approves` lists the handoff files that role must sign. Roles the project does not have are omitted. `AGENTS.md` is not shared by a hook: it is committed to the project repo like any file.

## 2. Approval
- `status: approved` is set only when every role whose `approves` lists the file has signed. A role signs every file it lists, its own included (the design owner signs `01-design.md`, which covers its `01-design-<page>.md` files; a change to one of them sets `01-design.md` back to `draft`). Each signature is the role key added to `approved-by: [backend, frontend]` in the file's frontmatter, written when that owner says so in chat. An agent never writes `approved-by`.
- `approved-by` is a record, not an access control: nothing stops another person editing it.
- `03-be-done*.md` and `04-*-done*.md` become `done` by their own role's owner.

## 3. Order (replaces the serial order of `agent-workflow` §3)
- `design` writes `01-design.md` (`/plan-design`); the backend owner writes `02-contract.md` (`/plan-contract`).
- `frontend` and `mobile` may plan and start as soon as `02-contract.md` (and `01-design.md` when the feature has UI) is approved. `03-be-done.md` is not required: plan from the contract, write `Design vs backend: not yet checked (backend not done)` in the plan header, and run the check as a new task when `03-be-done.md` is done.
- `backend` and `frontend` both build against `02-contract.md`; neither edits it.

## 4. Change requests
A role that needs the contract or design changed writes `docs/handoffs/<feature>/change-requests/NN-<slug>.md`:
```
---
status: open        # open | acked | applied
from: <role>
affects: [<roles>]
files: [<handoff files the change touches>]
acked-by: []
---
Change: <what, as the exact new text>
Reason: <why>
```
1. The owner of the changed file applies `skills/plan-contract/references/delta.md` (files go back to `draft`), then sets `status: acked` once every role in `affects` is in `acked-by`, and `applied` after the files are approved again. When `02-contract.md` changed, the design owner re-checks `01-design.md` against it (`/review-standards handoff <feature>`), even if the design was supplied.
2. While a request that lists your role is `open` or `acked`, do not launch new tasks that read a file in its `files:`; finish the running task and report.
3. Plans read the open requests of their feature before writing tasks and list them in the plan header as `Change requests:`.

## 5. Open questions
Tag each item in `00-brief.md` `Open questions` with who must answer: `(from backend) → design`. An item with no owner goes to the `owner` of the role that wrote the file. The unanswered-or-`assumed:` list of `SKILL.md` §3 is shown per role owner.

## 6. Status
`/team-status <feature>` shows who is blocked on whom and flags a file marked `approved` that is missing a signature (table from `tools/handoff-status.sh`, optionally published as an Artifact page). The files in the repo stay the only source of truth.

## 7. Handoff files in git
`docs/handoffs/` is committed with the code: changes to it go on the branch of the role that made them, merged before another role depends on them. Agents never run git; each owner commits their own handoff files through `/github-flow`.
