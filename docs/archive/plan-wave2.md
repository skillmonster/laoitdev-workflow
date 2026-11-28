# Plan: wave 2 (backend side), from the dental-clinic test

Status: draft, waiting for approval. No plugin file changed by this plan yet. No git.
Follows `plan-safe-fixes.md` and `plan-safe-fixes-1b.md`. Item numbers point to `laoitdev-workflow-test-findings.md` (items 1 to 88, written by the backend test session).
Goal: fewer contradictions, clearer rules, fewer tokens. Every edit is logged with its time at the bottom.

## What the transcripts showed (checked, not guessed)

- Items 15 and 85 (`resolve-skill.sh` NOT FOUND) are not a bug of the plugin script. I ran it from `backend/` and it found `backend-standard` and `backend-mysql`. In the 4 agent transcripts with NOT FOUND the command was `bash ~/.cursor/tools/resolve-skill.sh`: the old copy, which does not search the plugin folder. The path comes from the old rule `~/.cursor/rules/agent-workflow.mdc`, which `~/.claude/CLAUDE.md` still imports, so every session carries two copies of the rule (more tokens, and two sets of paths). Fix is in the user's own files (group D).
- Test sessions use the plugin source folder as `Plugin root:`, so skill text is read live. Agent definitions (`agents/*.md`) are generated from `agents-src/` by `tools/build-hosts.sh`, and the installed copy is in `~/.claude/plugins/cache/laoitdev/laoitdev-workflow/0.1.0/`. Today `agents/backend.md` equals the cached copy. Whether a spawned agent reads the cached copy or the source is NOT verified: step B6 checks it before any agent edit is trusted.

## Group A: apply now (files the running frontend session does not read)

The frontend session reads `frontend.md`, `modes/code.md`, `review-standards/SKILL.md`, `resolve-skill.sh`, `plan-fe`. None of those is in group A.

| # | File | Change | Items |
|---|---|---|---|
| A1 | `agents-src/backend.md`, new rule 10 "Shell" | Every command must end by itself: no command that waits for stdin (`cat > file` with no input), no background process left running at the end, no `rm -rf` (remove named files). Containers: as decision C1 says. Report any file created outside the repo under `Open questions`. | 19, 42, 43, 49, 50 |
| A2 | same file, done-file template and rule 3 | Under the template: "An open question that would change an endpoint's request, response or Errors line is a Contract change request, not an open question." Under `Tests`: when you report mutation checks, list each mutant in one line, not only a count. | 54, 71 |
| A3 | same file line "Caps"; `skills/plan-be/SKILL.md` task format and caps; `skills/review-standards/modes/plan.md` check 7 | Make the three cap sentences identical. Add: request and response types of a slice go in the slice's own new file, not into an existing models file; a test file that is edited only because this task changes a function signature does not count as a modified file; a helper move lists its callers (already in step 6a). | 7, 58, 65, 79 |
| A4 | `skills/plan-be/SKILL.md` skills table row 24 | "SQL, schema, migrations, transactions" becomes "any SQL statement (query, migration, transaction)". Still one database skill only. | 47, 68 |
| A5 | `skills/plan-be/SKILL.md`, first-task rules and `tests:` guidance | The scaffold task is `review: yes` and its `done-when` names graceful shutdown, HTTP and DB timeouts, one error handler for the framework, the request log. A test that deletes or drops data refuses a database whose name does not end in `_test` or `_it`. | 77, 84 |
| A6 | same file, step after approval (where `Invariants` is appended) | One sentence: text about another task's behaviour in a prompt quotes the code line or the done file, never a paraphrase. | 69, 74 |
| A7 | `agents-src/contract.md` Standards check items | Add: (a) every `Rule:` of `00-brief.md` that refuses or limits an action appears as an error status on the endpoint it affects; (b) 422 only on an endpoint that has input to validate; (c) an approve, decline or confirm endpoint carries what the decider reviewed, or says why not; (d) every state a thing can reach has a way out or is marked final. | 26, 40, 51, 66 |
| A8 | `skills/backend-mysql/SKILL.md` "Transactions" (mirror in `backend-postgres` only if it has the same section) | Two lines: a transaction that reads more than once, or reads then writes, states its isolation level in the begin options and does not rely on the server default; a fake driver in tests must implement `BeginTx` to accept it. | 46, 80 |
| A9 | `skills/agent-workflow/SKILL.md` §4 | One clause: after each agent finishes, compare `Skills read` with the task's `skills:`; a listed skill that is missing: resume the agent once with its name. This is the only always-on change. | 16, 34 |

## Group B: apply after the frontend run ends (files it reads)

| # | File | Change | Items |
|---|---|---|---|
| B1 | `skills/review-standards/modes/code.md` step 2 | No git (`AGENTS.md` says so, or `git status` fails): pass the file list. For a refactor claimed as "no behaviour change", the orchestrator copies the files before the task and the reviewer reads both copies. | 17, 61, 82 |
| B2 | `skills/review-standards/SKILL.md` report shape | Three buckets: fix by the writer; needs a user decision; note. A finding that is only a missing line in an endpoint's Errors list is shown with the exact line, and the orchestrator may apply it after the user approves the contract change (no contract agent run). Path for other contract-change findings: decision C3. | 20, 28, 53 |
| B3 | `modes/code.md`, check list | Mirror of A2: an open question that changes an endpoint is reported as a missing Contract change request; a mutation claim without a list is reported. | 54, 71 |
| B4 | `modes/handoff.md` check (a) | Mirror of A7(a): each enforced `Rule:` appears as an error status. | 51 |
| B5 | `tools/build-hosts.sh`, then `--check` | Regenerate `agents/`, `cursor/agents/`, `codex/agents/` from `agents-src/` after A1 to A3 and A7. | — |
| B6 | installed copy | Copy or update the plugin cache (or reinstall), then `diff -q agents/backend.md ~/.claude/plugins/cache/laoitdev/laoitdev-workflow/0.1.0/agents/backend.md`. Start one small agent and check that it shows the new rule. Until this passes, no agent edit counts as live. (Done, see Applied.) | — |

Contradictions found by the dry-run (added 2026-11-27 on the user's decision; dry-run note numbers in the last column). B7 to B15 touch backend-side files and could go now; they wait for the frontend run so that all of group B lands in one pass.

| # | File | Change | Notes |
|---|---|---|---|
| B7 | `skills/backend-logging/SKILL.md` | One sentence: when `structured-logging` is also listed, its log shape wins: error fields use its `err` object, not `zap.Error(err)`. | 14 |
| B8 | `skills/plan-be/SKILL.md` step 7 and task format; `modes/plan.md` check 7 | The `probe: yes` criterion also covers a real-database run task (my A11 text contradicted the task it asks for). | 7, 31 |
| B9 | `skills/plan-be/SKILL.md` step 5a | Say "run the step 6 lookups first, then the Grill" instead of pointing forward to step 6. | 2 |
| B10 | `modes/plan.md` checks 4 and 8 | A `read-also:` path and a `use`/`extend` target may be created by an earlier task of the same plan, as check 4 already allows for `files:`. | 6 |
| B11 | `skills/backend-standard/SKILL.md` (two places with `go 1.27.3`) | Set the newest Go version the local toolchain can run; when that is lower than the skill's version, record it in the plan header. | 3, 11 |
| B12 | `skills/backend-standard/assets/.../utils/pagination.go` (both copies) | `ParsePagination` returns an error for a page or pageSize out of range instead of clamping, as `backend-request-response` requires (422 through the shared validator). | 15, 20 |
| B13 | `agents-src/backend.md` step 5 and template | `03-be-done.md` is one file per feature: a task appends a `## Task N: <title>` section with the template's parts; the header stays. | 12 |
| B14 | `agents-src/backend.md` rule 5; `modes/code.md` step 2 (with B1) | Read-only git (`status`, `diff`) is allowed; when the project has no git, skip it and say so. | 22 |
| B15 | `skills/plan-be/SKILL.md` step 6a and `reuse:` format; `agents-src/backend.md` reuse scan rule 4 | One rule in both places: the first task that needs a helper a second file could use plans it in the shared package as its own `files:` entry (even when nothing exists yet), and later tasks' `reuse:` lines name it. Replaces "create the shared version, leave the old callers alone". | 23, 24, 28; dental 36, 64 |
| B16 | `skills/plan-be/SKILL.md` `probe:` text | The criterion reads the code the task will write, not its title: a task whose update or delete takes a row lock (`FOR UPDATE`, a relative `UPDATE` guarded by a check) is `probe: yes`. | 26 |
| B17 | `agents-src/backend.md` rule 10 | Do not stop, reuse or remove a container you did not create; name yours after the task. | 16 |
| B18 | `skills/agent-workflow/SKILL.md` §3 or `delta.md` | After a task replaces or removes a helper that later task blocks name in `reuse:`, update those lines before launching the next task and record it in `plan-notes.md`. | 20; dental 67 |
| B19 | `skills/plan-be/SKILL.md` scaffold task | When `structured-logging` is listed, the scaffold task provides the request-scoped logger (or context key) that services use for `request_id`. | 18 |
| B20 | `agents-src/backend.md` rule 3 | Decide C5 (keep or drop `ponytail` for agents); the dry-run read it in every task. | 10 |

Not added (external): the old copies in `~/.claude/commands/`, `~/.claude/review-standards/` and the `@import` in `~/.claude/CLAUDE.md` are group D, the user's files.

Contradictions found by the frontend run (added 2026-11-27 14:00 from `test-notes-fe.md` notes 1 to 69, each checked with `rg` against the plugin text; frontend note numbers in the last column). Not yet approved. B13 and B14 also apply to `agents-src/frontend.md` (04-fe-done.md reached 634 lines; the agent ran a read-only `git diff` by habit, notes 63).

| # | File | Change | Notes |
|---|---|---|---|
| B21 | `modes/code.md` step 3 | `rg -h '^  skills:'` prints ripgrep's help, not the lines without file names; use `rg --no-filename`. | 69 |
| B22 | `modes/code.md` step 4 vs the `03-be-done.md` and `04-fe-done.md` templates | The reviewer is told to check "the Standards check in the done file", but neither template has that section (it is a line of the agent's chat report). Smallest fix: step 3 pastes the writer's `Standards check` line into the brief, and step 4 says "in the brief". | 22 |
| B23 | `skills/review-standards/SKILL.md` speed rule 2 vs `modes/code.md` step 4 | "At most about 15 file reads in total" against "read each listed skill by absolute path": with 9 skills listed, reviewers read 3 (task 14) or all 9 (tasks 6, 10, 11), so rule coverage differs per review. One rule: the 15-read cap counts code files; every listed skill is read (the sections that apply), and the report names any skill not read. | 53 |
| B24 | `skills/review-standards/SKILL.md` speed rule 4 | Only `Accepted: yes` is "settled", so a known deviation recorded as `Accepted: no` comes back as a Major in every review. Add: a deviation already in the done file is reported once as one `open deviation` line, never as a finding. | 23 |
| B25 | `modes/plan.md` check 1 vs `plan-be` step 7 and `plan-fe` step 10 | The plan commands require `Execution` and `Invariants` in the header; check 1 does not test them, so both dental plans had no `Invariants` line and passed. Add both to check 1. `Baseline` is read by the orchestrator step (`rg '^(Execution|Parallel|Baseline|Invariants):'`) but no header list defines it: add it to both header lists (`Baseline: none` allowed) or drop it from the `rg`. | 1; dental be 23, 29 |
| B26 | `skills/frontend-filter-pattern/SKILL.md` lines 34 to 35, `skills/feature-architecture/SKILL.md` line 212 vs `skills/react-tanstack-router/SKILL.md` line 69 | `fallback(z.string().optional(), undefined)` throws "expected nonoptional" for a missing param with `@tanstack/zod-adapter` 1.167 + Zod 4.6 (proved by a test in task 9); the router skill already says plain `.optional()` is fine for optional filters. Make the three agree: `fallback(...).default(...)` only for fields with a default; optional fields use `.optional().catch(undefined)`. | 27, 29 |
| B27 | `skills/tanstack-form/SKILL.md` line 76 (`createOnSubmitInvalidFocusHandler(() => formRef.current)`) | Fails the installed `react-hooks/refs` lint rule (ref read in a closure created during render); the agent wrote its own util. Needs a check against the installed plugin before the text changes (W2b-style): one sentence on the lint-safe form, or a note that the project lint may reject it. | 21 |
| B28 | `agents-src/frontend.md` step 6a.2 and template (`390`) vs `ui-audit` ("320 and one phone width 360-430") and the browser tool's mobile preset (375) | The agent cannot set 390 in the pane, so it captured 375 and reported it. Say: 320 and one phone width between 360 and 430 (the tool's preset counts); name the width in the report. | 41 |
| B29 | `skills/feature-architecture/SKILL.md`, `skills/plan-fe/SKILL.md` step 9 and caps, `modes/plan.md` check 7 | The lint rule `react-refresh/only-export-components` forces the page component, a context and its hook into their own files, so every screen task had 13 to 17 new files against the cap of 12 and the plan never listed those files (12 of 20 tasks over or bent a cap). Add the rule to `feature-architecture` (route file exports only the route; page, context and hook each in their own file) so step 9 lists them, and exempt "the page component file next to its route" from the new-file cap the way the barrel file is exempt from the modified cap. The cap numbers themselves: decision C8. | 13, 31, 40, 45, 61, 68 |
| B30 | `skills/agent-workflow/SKILL.md` §3 (with B18) | The orchestrator pasted a growing carry-over block by hand (cache keys to invalidate, Zod 4 search params, shared `Payment` type) because no agent reads `plan-notes.md`. The `Invariants` header line already exists for this: after a review finding that later tasks must honour, the orchestrator appends one line to `Invariants` (B25 makes the line required) instead of prompt text. | 26, 32, 44; dental be 23, 29 |

Checked and not a contradiction: note 7 (`core-infrastructure.md` line 80 imports a type from `features/auth` into `core/`); `feature-architecture` has no rule that `core/` must not import from `features/`, so the agent applied its own rule. Whether there should be one is yours (C9).

Additions the frontend run asks for (not contradictions; small, each one sentence; approve separately or drop):
- `modes/code.md` money checks or `tanstack-form`: a double-submit test also clicks right after the success response, not only before it (the task-15 bug: `isSubmitting` resets while the dialog fades out, a second payment was recorded). Note 56.
- `agents-src/backend.md` and `frontend.md` report shape: `Skills read` marks a partial read as `(partial: <what was skipped>)`; today a reviewer or orchestrator finds it only by reading the prose. Notes 12, 15.
- `skills/react-tanstack-router/SKILL.md`: `routeTree.gen.ts` is generated by the Vite plugin on `dev` or `build`; on a fresh checkout run the build once before `typecheck`. Note 8.

New decisions for you (group C, added):
- C8 Frontend caps: keep 12 new / 4 modified with the B29 exemption, or raise them. Measured: 12 of 20 tasks exceeded or bent a cap; the overrun was always the lint-forced files, not extra scope.
- C9 Should `feature-architecture` forbid `core/` importing from `features/` (then `core-infrastructure.md` line 80 and 316 change), or allow it?
- C10 Who decides adding test tooling (`jsdom`, `@testing-library/react`) to a project: a reviewer suggested it, the orchestrator refused for lack of a rule. Note 57.
- C11 A step that compares `01-design.md` assumptions with the finished backend before `/plan-fe` runs (slot stays Taken in design, freed in backend; Bill lacks the refund fields the design shows). Costs one read of `03-be-done.md`; today the mismatch surfaces at build time. Notes 37, 45.
- C12 A last "wiring" task in every frontend plan that owns the `shortcut:` href links to routes built later, the shell fixes found by later screens, and a final `bun run build`. Notes 24, 60, 65.

Group D (added): `~/.claude/agents/frontend.md` is a second agent type named `frontend` beside `laoitdev-workflow:frontend` (note 2); agents also read `~/.claude/skills/ponytail` as the nearest copy (notes 3, 10). Both are your files.

## Group A2: token cuts approved in chat (applied 2026-11-27 11:13)

Decided by the user after the cost analysis ("ทำได้เลย แล้ว dry-run"): the two low-risk cuts, C1 in its limited form; C2 and C3 stay undecided.

| # | File | Change |
|---|---|---|
| A10 | `agents-src/backend.md` rule 10 | Reads and searches that do not depend on each other go in one turn as parallel tool calls; a call that needs an earlier result waits. (79% of the 1,367 agent turns measured in the backend run made exactly one tool call.) |
| A11 | same rule 10; `skills/plan-be/SKILL.md` task format and step 7; `modes/plan.md` check 7 | New task field `probe: yes|no`. `yes` only for a task with a migration, a lock or concurrent writes: a throwaway database container is allowed (no published port, or 127.0.0.1 only; removed before the agent finishes). `no`: unit tests and fake drivers, still required. A real-database run is its own task right after the migration task, and again as the last task when a later task has `probe: yes`. Plan review checks the field. |

| A12 | `agents-src/backend.md` Caps; `skills/plan-be/SKILL.md` caps; `modes/plan.md` check 7 | The scaffold task of a new project is not held to the new-file cap (it copies the bootstrap starters and is reviewed whole, `review: yes` from A5). Decided by the user when the dry-run plan review failed check 7 on a 21-file scaffold task (15 production, 6 test). The cap of 6 new files stays for every other task; in the dental run no slice task broke it. Applied at 11:24, while the dry-run session was still waiting for the user's plan approval, so its task 1 agent reads the new text. Sizes: `backend.md` 12,525; `plan-be` 14,743; `plan.md` 6,448. Checks passed again. |

Not done on purpose: the same parallel-calls sentence in `agents-src/frontend.md`. The frontend test session launches a new `frontend` agent per task from the source files, so the edit would change its run halfway. It goes in with group B.
Sizes: `backend.md` 12,086 to 12,417; `plan-be` 14,201 to 14,613; `plan.md` 6,247 to 6,380. `build-hosts.sh --check`, `check-plugin.sh` (61 skills) and `claude plugin validate .` passed.

Dry-run: new empty project `~/workspace/dryrun-supplies` (one backend repo, `AGENTS.md` written by me with the same shape as the dental project), plugin installed there with `--scope local` (this also refreshed the cache copy; agents read the source anyway, see B6). Session started on Sonnet 5.5 so the cost compares with the dental run (also Sonnet). Feature: dental supplies inventory, about 8 endpoints, backend only (so `/plan-be` with its own Grill; the contract agent and A7 are not exercised). Measure afterwards from the transcripts: cost and turns per task, share of single-call turns, `probe:` use, fix rounds, review findings.

## Dry-run result (measured 2026-11-27 from the transcripts; weights cache read 0.1, cache write 1.25, output 5)

Final: 11 tasks (8 planned + 3 from user decisions), 17 agents, 346 turns, agents 8.6M weighted + orchestrator 4.5M = 13.1M, about 1.9M per endpoint (7 endpoints). Task 11 (transaction timeout, `review: yes`, incl. fix round): 774K, 35 turns; its review 173K; part 2 final review 155K. One user decision open (Thai name collation). The table below was taken at task 10 and is unchanged otherwise.

| Measure | Dental backend (62 agents, 25 endpoints) | Dry-run (15 agents, 7 endpoints) |
|---|---|---|
| Start context per agent | 60K | 59K |
| Writer, no-review slice task (weighted) | tasks 7, 8, 9, 22, 23, 27: 330K to 980K, avg about 560K, avg 22 turns | tasks 4, 5, 7: 474K to 643K, avg about 570K, avg 20 turns |
| Writer, review task with concurrency (incl. fix round) | tasks 12 to 21, 24, 25, 28: 1.07M to 2.80M | task 6: 1.65M (55 turns); task 8 real-DB run: 1.27M |
| Per-task reviewer | 114K to 416K | 124K to 274K |
| Final review + its fix round | 646K + 1,327K + 1,469K | 413K + about 260K (inside task 8's row) |
| Orchestrator | 14.9M (25% of all) | 3.8M (33% of all) |
| Turns with exactly one tool call | 78% | 85% |
| Weighted total per endpoint (agents + orchestrator, backend only) | about 2.3M | about 1.6M |

Reading: per comparable task nothing went down (same start context, same turns, same cost). The parallel-calls rule (A10) did not change tool-call batching; agents batch inside one Bash command instead, as they already did. The 30% lower cost per endpoint comes from a smaller, simpler feature (no money rules, no contract reopens), not from the edits. What the edits did buy: `probe: no` tasks ran no container (4 of 4), `probe: yes` tasks cleaned up (4 of 4); the scaffold review found 4 real Majors at task 1 (cost 0.29M) where the dental run paid about 2.8M for the final review and fix of the same class; the real-DB task found a real bug (pool starvation) that unit tests and a review missed; the database-name guard was built. Not fixed: cross-task duplicate helpers (final review: 7 Majors, mostly that), the ponytail leak, the `probe:` criterion by task title (task 4 took a row lock with `probe: no`).

New finding with the largest effect: `~/.claude/commands/plan-be.md`, `plan-fe.md`, `plan-contract.md`, `plan-mobile.md`, `project-profile.md`, `review-standards.md` (68 KB, 2026-11-25) and `~/.claude/review-standards/*.md` are old copies that the Skill tool expands instead of the plugin's skills (the dry-run orchestrator saw a `plan-be` with no Grill step, no `probe:`, old `~/.cursor/tools` path, and read the plugin file by hand; its notes 1 and 4). The dental run most likely planned with the old text too. Until they are removed, no run tests the plugin's plan skills.

## Frontend run result (measured 2026-11-27 14:10 from the transcripts, same weights; the run finished with 156 tests, 10 task reviews, a two-part whole-plan review and two fix agents; no plugin change of wave 2 was live for it, so this is the baseline)

| Part | Runs | Weighted tokens | Note |
|---|---|---|---|
| Writers, screen tasks (6, 7, 9 to 20) | 14 | 44.8M (avg 3.2M, avg 92 turns) | the visual loop: 56 to 159 turns per task, cache read is 75% of the cost |
| Writers, non-screen tasks (1 to 5, 8) | 6 | 2.2M (avg 0.36M) | same shape as a backend slice task |
| Task reviews | 10 | 5.7M (avg 0.57M) | every one but task 18 found 1 to 4 real defects; two money bugs |
| Whole-plan review | 2 | 3.9M | 21 cross-task items the task reviews could not see |
| Whole-plan fix agents | 2 | 3.3M | |
| Orchestrator | 1 | 4.9M (8%) | read the plan task by task; backend orchestrator was 25% |
| Total | 34 agents | 64.7M, 3.2M per task | backend dental: 60.1M, 2.1M per task (28 tasks) |

Single-call turns 65% (backend 78%) with no parallel-reads rule in `frontend.md`: confirms A10 has no effect; drop it in group B.
Where the frontend money goes: a screen task costs 9 times a non-screen task, and the visual loop found real defects in every screen task (a11y gaps, a 401 reload on sign-out, 7 table defects in task 9), so it stays. Candidates to measure before cutting (W2b): screenshots per round, the stub server setup repeated in every task (a shared stub the plan builds once), and the start context of 61K.

## Group L: logging made complete (asked 2026-11-27 14:30: "ต้องทำให้ครบ"; not yet approved)

Goal: one JSON line per event that says what happened, where, to whom and during what, without opening another file; and the same shape from the skill text, the starter and the code agents write. What the checks found (all with `rg`, 2026-11-27):

- `structured-logging/references/go.md` is written for **zerolog** (`internal/logging/logger.go`, `zerolog.Ctx`, `MarshalZerologObject`), while `backend-standard`, its starter and `backend-logging` use **zap**. A Go task that lists both skills gets two libraries. The dry-run agent picked zap and wrote its own helpers; dental used `zap.Error` 65 times with no `request_id`.
- Middleware order contradicts: `backend-standard` "Middleware order" puts `Recover` outermost, `go.md` puts logging outermost. With `Recover` outermost a panicked request gets no request line (the panic unwinds through the logger's `c.Next()`), so logging outermost is the one that keeps "one line per request".
- `go.md` logs the route pattern (`c.Route().Path`); the starter, dental and dry-run log `c.Path()` (unbounded cardinality, which the contract's noise rules forbid).
- The contract has no field for the actor and no rule that a `warn`/`error` line carries the entity ids and the `step`; `backend-logging` shows `zap.Int("user_id", id)` against "IDs are strings".
- The starter (`assets/` and `assets/v3/`) emits zap defaults (`ts`, `msg`, float time, `took` as a duration), no `service`/`env`, no request id, `zap.Any("panic", r)`.
- B7 (one sentence on `err`) is too small for this; L3 replaces it.

| # | File | Change | Replaces |
|---|---|---|---|
| L1 | `skills/structured-logging/SKILL.md` contract table, Errors, checklist | Add `actor_id` (⬤: mandatory on a line written inside a request that has an authenticated user; string). Add under Errors: "A `warn` or `error` line carries the id of every entity involved (`<entity>_id`, strings) and `step` when the operation has more than one step; reading the line must not require the code or the database." Add to Noise control: "`path` is the route pattern (`/api/v1/items/:id`), never the resolved URL." Checklist gets the three. | — |
| L2 | `skills/structured-logging/references/go.md` (rewrite, same size) | zap instead of zerolog, since the stack skills and starter are zap: logger config (keys `time`/`message`, UTC milliseconds, stdout, no stacktrace or caller, `service` and `env` as base fields, `LOG_LEVEL`, console encoder only in `local`), request middleware (adopt or generate `X-Request-ID`, echo it, child logger stored in the Fiber context, one `request completed` line with `event: http.request`, route pattern, `status`, `duration_ms` as `Int64`, level by status, skip `/health`), `ErrField(err)` as `zap.Dict("err", type, message, code, status)`, `actor_id` from the auth context, slow-query line by name, redaction (never `zap.Any` on a request or user type; `MarshalLogObject` on sensitive types), gotchas (`zap.Error` key is `error`; `zap.Duration` is not `duration_ms`). One line keeps slog/zerolog as "mirror the names" alternatives. v2 and v3 differences stay as today. | — |
| L3 | `skills/backend-logging/SKILL.md` | First paragraph: "`structured-logging` owns the field names and shapes; this skill owns who logs and at which level." Replace the four `zap.Error(err)` with `utils.ErrField(err)`; the example `zap.Int("user_id", id)` becomes `zap.String("actor_id", ...)`; "What to attach" lists: `request_id` (from the child logger, never by hand), `actor_id`, every entity id as a string, `event`, `step` for a multi-step operation; a line on `LogRejected`/`LogFailed` helpers when the project has them. | B7 |
| L4 | `skills/backend-standard/assets/` and `assets/v3/` | Port from the dry-run (Fiber v3, adapted to v2 too): `internal/utils/logging.go` (`RequestIDField`, `ErrField`, `ActorField`), `internal/middleware/logging.go` (as L2), `internal/middleware/recover.go` (panic through `ErrField`, typed 500), `cmd/api/main.go` (`newLogger(cfg)` with the L2 config; `zap.NewProduction()` removed; `zap.Error` replaced). `ErrField` reads `code`/`status` from the `backend-error-validation` typed error when the project has it, else type and message only. `references/bootstrap.md` table and checklist get the new file and "every log line passes the `structured-logging` checklist". | — |
| L5 | `skills/backend-standard/SKILL.md` "Middleware order" | Logging outermost, then `Recover`, then auth, with the one-line reason above; the folder tree names `utils/logging.go`. | — |
| L6 | `skills/plan-be/SKILL.md` scaffold `done-when` (with B19) and `modes/code.md` | Scaffold `done-when` adds: "a request line and an error line from the running app each pass the `structured-logging` checklist (`request_id`, `err` object, `service`, `env`, ISO time)". Reviewer instruction adds one clause: when `structured-logging` is listed, check key names (`err` object, `request_id`, `actor_id`, route pattern) with `rg` over the diff. | extends B19 |

Not in L: the TypeScript side (`references/typescript.md`, pino) is untouched; the plan-be skills table already lists both logging skills for "any log statement" (line 26), so dental's gap was the plan, not the table. Order: L1, L2, L3, then L4 and L5 (code), then L6; `go build ./...` on a copy of each starter after L4; `rg -n "zap.Error\(" skills/backend-logging skills/backend-standard/assets` must return nothing; sizes before and after in Applied.
Risks: L2 and L4 are the largest text changes of wave 2 (about 8 KB rewritten, 6 Go files); the starter has no `AppError` type, so `ErrField` in the starter carries `type` and `message` only until `backend-error-validation` is applied; raising `actor_id` to mandatory makes reviewers flag older projects that have no auth context (they write `actor_id` only when there is a user, by the rule's wording).

## Group W2b: needs a measurement first (not in this approval)

- Shrink the big skills that every backend task reads: `structured-logging` 13.0K, `backend-standard` 12.7K, `backend-request-response` 11.6K, `backend-crud` 9.4K characters. First measure, from the 20 writer transcripts, which sections no task read; move only those into `references/`. Skills are about 6% of weighted cache reads, so expect a modest saving; the large cost is turns times context.
- Trim parts of `designer.md` and `frontend.md` (18K characters each) that agents never use: only after the frontend run is measured.
- Whole-run cost including reviewers (3.0M reviewer-side tokens in the session's reports, not measured by me).

## Group C: decisions for you (I will not decide these)

1. **C1** Throwaway Docker MySQL by agents (items 18, 37, 44, 83): allowed or not; with a `probe:` field on the tasks that deserve it; one integration test on a real database right after the migration task and again every few tasks. Until you decide, A1 says nothing about containers.
2. **C2** May the money tasks of one endpoint family run as one task under one review (item 7)? Today 25 endpoints became 28 tasks.
3. **C3** Where a review finding that needs a contract change goes (item 20), beyond the Errors-line shortcut in B2.
4. **C4** Limit for the "merge small tasks" rule (about 20 turns was my suggestion, undecided).
5. **C5** `backend.md` makes agents read `ponytail` (3.5K characters) while item 10 calls that a leak. Keep it (my suggestion, it is small and written in the agent) or drop it.
6. **C6** Size limit for a fix round the orchestrator can check alone (item 78: one round touched 8 production and 7 test files).
7. **C7** Item 70 (a rule added late that changes an earlier task, so task 24 ran while the approve race was open): my suggestion is to only record the gap in `plan-notes.md`, no new mechanism.

## Group D: your own files (I will not touch them without your yes)

- Remove the `@import` of `~/.cursor/rules/agent-workflow.mdc` from `~/.claude/CLAUDE.md`. Effect: one rule copy per session, correct tool paths. It also changes every other project you use with that file; do it after you decide the plugin is the only source.
- The old `~/.cursor/tools/resolve-skill.sh` can stay; nothing in the plugin calls it.

## Token effect (character count, not measured)

- Always-on: A9 about +40 tokens in `agent-workflow` (injected every session).
- Read by every backend agent run: A1 to A3 about +150 tokens in `backend.md`; with about 30 turns of cached context that is small but not zero. `plan-be` about +120 on invoke, `contract.md` about +120, `backend-mysql` about +40.
- Net: about +300 tokens per backend task context, so this wave adds cost. The expected return is fewer fix rounds (10K to 40K each) and fewer contract reopens (about 100K each), and no 55-minute hung command. That is a hypothesis until a new run is measured. A real cut comes from D (one rule copy) and from W2b.

## Checks after the edits

1. `bash tools/build-hosts.sh --check`, `bash tools/check-plugin.sh`, `claude plugin validate .` pass.
2. Re-read each edited paragraph with its neighbours; the three cap sentences (A3) say the same thing; `backend.md` Standards check matches `modes/code.md`.
3. `claude plugin details` sizes for `agent-workflow`, `plan-be` and the always-on total (8,455 tokens before round 1).
4. B6 passes.
5. Not checked by these steps: that a model follows the new rules. That needs a new run on a small feature (about 8 endpoints) and a count of contract reopens, contract-gap findings and cost per task.

## Risks

- A9 and the A edits are read live by the running frontend session only if it re-reads them after a context summary; the frontend agents (`frontend.md`) are not touched, so the run stays comparable.
- If B6 shows agents read the cached copy, all agent edits wait for a reinstall; the skill edits (A3 to A8) are unaffected.
- The ratio of fix rounds to rules is a guess from one feature in one stack (Go, MySQL).

## Applied (filled in during the work)

Group A approved by the user on 2026-11-27 and applied at about 10:10 to 10:18 (local time; one clock reading at 10:18, no per-file times). Groups B, W2b, C and D not started.

| File | Edit # |
|---|---|
| `agents-src/backend.md` | A1 (rule 10), A2 (contract-change sentence in step 3, mutant list in the Tests line), A3 (caps sentence plus own-file rule for request and response types) |
| `skills/plan-be/SKILL.md` | A3 (caps), A4 (skills table row), A5 (scaffold task `review: yes` and its `done-when`, drop-data test guard in `tests:`, `review:` line), A6 (quote the code in prompts) |
| `skills/review-standards/modes/plan.md` | A3 (check 7 caps) |
| `agents-src/contract.md` | A7 (four Standards check items) |
| `skills/backend-mysql/SKILL.md` | A8 (the sample now passes `sql.LevelRepeatableRead` in `BeginTx`, plus a three-line rule) |
| `skills/agent-workflow/SKILL.md` | A9 (one clause in §4) |

Not mirrored: `backend-postgres` Transactions. It already says the default isolation is READ COMMITTED and tells the writer to lock rows, which is a different rule; copying the MySQL line would contradict it. Left as is.
Generated files rebuilt: `bash tools/build-hosts.sh` then `--check` passed (`agents/`, `cursor/agents/`, `codex/agents/`). Step B5 is done for these edits; B6 (cache copy) is not done.
Sizes in characters: `backend.md` 11,285 to 12,086; `contract.md` 5,948 to 6,317; `plan-be` 13,674 to 14,201 (about, from the earlier read); `agent-workflow` 7,711 to 7,829; `backend-mysql` 6,367 to 6,650; `plan.md` 6,102 to 6,247.
Checks run: `bash tools/check-plugin.sh` passed (61 skills); `claude plugin validate .` passed with the known warnings; the three cap sentences read the same. Not run: the per-skill sizes from `claude plugin details`, and any model run with the new text.

B6 done (approved by the user, run the same day): a fresh session in `dental-clinic-test` launched `laoitdev-workflow:backend` and asked it to quote its own instructions. It quoted the new rule 10 (Shell) and the new `Caps:` sentence word for word, so a new session reads the agent text from the plugin source, not from the cache copy. The cache copy under `~/.claude/plugins/cache/laoitdev/` is stale and was not used (it still lacks `delta.md`). Cost of the check: about 59K tokens for the sub-agent. Limit: sessions that were already running when the edits were made (the two test sessions) keep the older agent text; only sessions started after the edit see it. Not tested: `contract` agent text (same mechanism, assumed).

### Applied: groups B and L (2026-11-27 14:45, approved "อนุมัติ B และ L ทำได้เลย")

Done, with `rg` checks and `bash tools/build-hosts.sh --check` OK:
- B1, B3, B14, B21, B22, L6 in `modes/code.md` (6,1xx → 8,036 chars); B2, B23, B24 in `review-standards/SKILL.md` (→ 4,135); B8, B10, B16, B25, B29 in `modes/plan.md` (6,448 → 6,880); B4 in `modes/handoff.md`.
- B8, B9, B15, B16, B19+L6, B25 in `plan-be/SKILL.md` (14,743 → 15,525); B25, B29 in `plan-fe/SKILL.md` (18,017 → 18,381); B18+B30 in `agent-workflow/SKILL.md` (7,829 → 8,236, always-on).
- B13, B14, B15, B17 and A10 removed in `agents-src/backend.md` (12,525 → 12,907); B13, B14, B28 in `agents-src/frontend.md` (18,023 → 18,451); hosts regenerated.
- B26 in `feature-architecture` (line 212 and the example), `frontend-filter-pattern` (lines 20, 34, 35, 244) and `react-tanstack-router` line 69; B29 rule added to `feature-architecture` Core Invariants.
- B11 in `backend-standard/SKILL.md` "Go version" and router table, `references/bootstrap.md`, v3 `main.go` comment.
- B12: `ParsePagination` in both starters returns `(page, pageSize, err)` with a 422 `fiber.Error` out of range; `backend-crud/SKILL.md` step 4 and `references/user-list.md` handler updated (the example had used a struct return that never matched the starter).
- L1 in `structured-logging/SKILL.md` (13,042 → 13,798): `actor_id` row, warn/error context rule, route-pattern rule, three checklist items. L2: `references/go.md` rewritten for zap (7,848 → 8,965). L3 in `backend-logging/SKILL.md` (4,655 → 5,594), replaces B7. L5: middleware order and tree in `backend-standard/SKILL.md`.
- L4: `assets/` and `assets/v3/`: new `internal/utils/logging.go` (`WithLogger`, `Logger`, `ErrField`, `StatusOf`, `ActorField`, `IDField`), `middleware/logging.go` (request logger into ctx, `http.request` line, route pattern, level by status, `/health` skipped), `middleware/recover.go` (`Recover()`, panic through `ErrField`), `cmd/api/main.go` (`newLogger(cfg)`, order requestid → RequestLogger → Recover, v3 generator `fiberutils.UUIDv4`), `config.go` (`Env`, `LogLevel`).
- Verified: both starters compile and vet (`go build ./... && go vet ./...` on copies with `{module}` → `m`, Fiber v2.52.15 and v3.7.0, Go 1.26.10). Smoke run of the v3 copy (`app.Test`): a 404 service line carries `request_id`, `actor_id: "7"`, `item_id: "42"`, `err: {type, message, status: 404}`; the request line has `event: http.request`, `path: /api/v1/items/:id`, `status: 404`, `duration_ms`; a panic gives `panic recovered` with `err.type: middleware.panicError` plus a 500 request line, both with the same `request_id`; `/health` writes nothing. The v3 default request id was not a UUID, hence the generator line.

Skipped on purpose: B6 (done earlier), B7 (replaced by L3), B20 (waits for C5), B27 (needs a check against the installed `react-hooks/refs` rule first), the three "additions" and C8 to C12 (yours), group D (your files).
Not verified: no agent run has used the new text yet; `backend-standard/references/v2.md` and `v3.md` still describe the old `Recover(logger)` only if they mention it (`rg` found no mention); the dental and dry-run projects keep their own copies and are unchanged.

## Dry-run 2 result (`dryrun-logging`, supplier registry, 4 endpoints, 5 tasks, Sonnet; measured 2026-11-27 15:50, same weights)

| Part | Runs | Weighted | Note |
|---|---|---|---|
| Task 1 scaffold + migration (+2 resumes) | 1 | 1.11M | invented the error helpers the starter lacks (B2-2); 34 turns |
| Tasks 3, 4 slices | 2 | 1.64M | task 4 1.06M, 11 edits, shared files outside `files:` |
| Tasks 2, 5 real-DB runs | 2 | 0.82M | collation facts, test-infra defect; no code bug |
| Reviews (task 1, final) | 2 | 0.99M | 6 real bugs the writers' tests missed (non-numeric `page_size` → 200, bad JSON → 500, empty `?is_active=` → false, no `time_zone`, 422 without `errors[]`, missing `event`) |
| Orchestrator | 1 | 2.22M (33%) | ran plan review and re-verification itself |
| Total | 7 agents | 6.79M = 1.70M per endpoint | dry-run 1: 1.9M; dental: 2.3M. Single-call turns 80% |

New mechanisms all worked: header fields, `Invariants` line added after a user rule, `fix`/`decision`/`note` buckets with skills named, `probe:` respected (3 containers, all removed), real-DB task after migration, per-task sections in `03-be-done.md`, zero `zap.Error`, log lines pass the checklist, no git. Measured saving against dry-run 1 is 11% per endpoint; the scaffold alone cost 1.11M because it had to write what the starter should ship.

## Group B2: from dry-run 2's 57 notes (not yet approved)

| # | File | Change | Notes |
|---|---|---|---|
| B2-1 | `plan-be` scaffold task; `backend-standard` starter `main.go` | The scaffold task of a new project has `probe: yes` (it runs the app once to produce its log lines). The starter adds `GET /api/v1/ping` inside the protected group (kept; it is the auth health check) so a request line exists. "One error line" means a `warn` or `error` line with an `err` object; a 401 counts. | 2, 5, 17 |
| B2-2 | `backend-standard/assets` (v2, v3), `backend-error-validation`, `go.md` | Port from dry-run 2: `internal/errors` (typed error with `Code()`, `Status()`), `middleware/errorhandler.go` (the one `ErrorHandler`), `utils/request.go` (`PathID`, `Optional[T]`), `utils/validate.go` (`ValidateRequest`, `errors[]` body); `Auth`, `Recover` and `ParsePagination` return typed errors instead of writing JSON; `ParsePagination` parses the raw string (Fiber's `Query[int]` silently defaults on `abc`); `PageMeta` JSON keys camelCase (user decision in dry-run 2); `Auth` rebinds the ctx logger with `actor_id`. `go.md`: the request line is the one record of the response and carries `err` for every status ≥ 400 (the error handler receives the error); services log only unexpected failures; the request logger adds `path_id` from `c.Params("id")` when present, so a 409/422 line still names its entity. | 3, 4, 15, 21, 27, 40, 56 |
| B2-3 | `structured-logging/SKILL.md` noise rule | `path` is the route pattern when a route matched; otherwise the group pattern or `-` (a 401 from group auth, a 404 for an unknown path). | 16 |
| B2-4 | `backend-mysql/SKILL.md` | Collation: `utf8mb4_unicode_ci` equates `Cafe`/`Café`, Lao tone marks and all emoji; a unique text column chooses its collation on purpose (`utf8mb4_0900_as_cs` or `utf8mb4_bin`) and the plan's Grill asks "which spellings count as the same name". `RowsAffected` = 0 also when an UPDATE changes nothing: set `clientFoundRows=true` in the DSN (starter `db.go`), with `parseTime=true` and `time_zone`. `v3.md`: drop the Fiber patch number, say `go list -m -versions`. | 19, 24, 33, 46; review |
| B2-5 | `plan-be` step 5a and 8 | The Grill and the draft plan are shown together; tasks cite the brief's `Q` numbers; after the answers the plan is re-checked once. The Grill trigger on plain CRUD (6 questions for one unique field): decision C13. | 1, 13 |
| B2-6 | `plan-be` header; `backend-standard` layout | Define `(header only)` in `Skills loaded` for skills read to line 15; add `internal/errors/` to the folder tree. | 6, 7 |
| B2-7 | `review-standards/SKILL.md` speed rules 1, 2 | For a scaffold task or a whole-plan review the orchestrator passes paths and the reviewer reads and searches itself; the read cap is about 15 files per 1,000 changed lines; running `verify:` and a throwaway check (a module that probes the framework's bind behaviour) is allowed as evidence: it found two real bugs in dry-run 2 that no test had. | 22, 23, 54 |
| B2-8 | `agent-workflow` §3; `agents-src/backend.md` step 5 (B13) | An `assumed:` item that changes a file the next task reads stops the run until the user answers. A user decision on a finished task's file resumes that task's agent (measured +5 to 10K). A fix round or follow-up is written under the task's own section as `### Fix round`, never appended at the end; a resumed agent writes only about its own files. | 26, 28, 35, 57 |
| B2-9 | `plan-be` caps and `reuse:` | `go.mod`/`go.sum` may be listed and do not count as modified files; the first slice task after a scaffold is exempt from the modified cap (shared helpers get their first real caller); in a new project `reuse:` says `new <name> in <pkg> (new project)` without search terms; step 6a checks that `Optional[T]` and `PathID` exist or plans them in the scaffold. | 18, 36, 41, 44, 47 |
| B2-10 | `plan-be` real-DB task; `project-profile` conventions | The real-database task's `done-when` names `go vet -tags integration ./...` and `go test -race -tags integration -p 1 ./...` (`verify:` never compiles build-tagged files); `OpenTest` serialises on `GET_LOCK` or the `-p 1` is recorded in `conventions:`. | 32, 50 |
| B2-11 | `agents-src/backend.md` rule 10 | Delete every file you created outside the repo before you finish; probe secrets go in environment variables, never in files. | 48 |

Decisions added: C13 Grill threshold (should plain CRUD with one unique field fire 6 questions). C5 confirmed by dry-run 2: four of five agents read the user's `ponytail` copy because the session-start hook injects it (group D), not because the plugin asks.
Not changed by B2: `Skills loaded` paths (1 KB of absolute paths per plan; a saving too small to touch now).

### Applied: group B2 (2026-11-27 15:55, approved "Approve B2")

Done, with `rg` checks and `bash tools/build-hosts.sh --check` OK:
- B2-1: `plan-be` scaffold task has `probe: yes`, its `files:` name the starter's error/validate/request/logging helpers, the request line comes from the starter's `GET /api/v1/ping`, a 401 `warn` line counts as the error line; `modes/plan.md` check 7 allows `probe: yes` on the scaffold.
- B2-2: starter `assets/` and `assets/v3/`: new `internal/errors/errors.go` (typed `Error` with `Status()`/`Code()`, constructors incl. `Forbidden`), `utils/errors.go` (`ErrorHandler`, `HandleError(c, err)` returns the error), `utils/request.go` (`Optional[T]`, `PathID`), `utils/validate.go` (`NewValidator`, `ValidateRequest`); `response.go` lost its body-writing error helpers; `Auth()` returns typed 401 and adds `actor_id` to the request logger; `Recover()` returns a typed 500; `ParsePagination` parses the raw string (422 for `abc`, empty, out of range, page overflow), `PageMeta` camelCase; `RequestLogger` adds `path_id`; `main.go` sets `ErrorHandler`, HTTP timeouts, graceful shutdown, `/api/v1/ping`, `NewValidator`; `config.go` gained HTTP and DB timeout fields; `db.go` uses `mysql.NewConfig` with `ClientFoundRows`, `time_zone`, dial/IO timeouts. `backend-error-validation` samples now return typed errors (`HandleError(c, err)`, `ValidateRequest` → `return err`, v3 bind error → `return err`), `backend-crud` references use `utils.PathID` and `errors.NewBusinessError` and `utils.ErrField`; `backend-file-upload/references/examples.md` same two substitutions. `go.md`: request line is the one record of a response (`err`, `actor_id`, `path_id`), services log unexpected failures only, no hand-added `actor_id`.
- B2-3: `structured-logging` noise rule names the unmatched-route case.
- B2-4: `backend-mysql`: collation rule for UNIQUE text columns and `clientFoundRows`; `v3.md` version line uses `go list -m -versions`.
- B2-5, B2-6, B2-9, B2-10: `plan-be` Grill shown with the draft plan and the "which spellings count as the same" question, `(header only)` mark, `go.mod` and first-slice cap exceptions, `new … (new project)`, real-DB task command with `-tags integration -p 1`.
- B2-7: `review-standards` speed rules 1 and 2 (paths for scaffold and whole-plan reviews, verify and throwaway checks allowed as evidence, 15 reads per 1,000 changed lines).
- B2-8: `agent-workflow` §3 (blocking `assumed:` item, resume for a decision on a finished task) and `### Fix round` under the task's own section in `backend.md` and `frontend.md`.
- B2-11: `backend.md` rule 10 deletes files created outside the repo; probe secrets in env vars.
- Verified: both starters `go build ./... && go vet ./...` (Fiber v2.52.15, v3.7.0, validator v10). v3 smoke run through `app.Test`: 401 body `{message, code}` + warn request line with `err`; `/ping` 200 with `actor_id`; `page_size=abc` and `page=0` → 422 with `errors[].field`; `/items/007` → 422 on `id`, request line carries `path_id: "007"`; `/items/42` → service error line (`event`, `step`, `item_id`, `err`) + 404 request line with `path_id`; validation → 422 with two field errors; bad JSON → 400 `BAD_REQUEST` (bind text only in the log); panic → `panic recovered` + 500 request line, one `actor_id` each (a duplicate key was found by the smoke run and removed from `Recover`); unknown path → 404 `NOT_FOUND`, `path: "/"`.
Sizes: `plan-be` 15,525 → 17,015; `review-standards/SKILL.md` 4,135 → 4,419; `structured-logging/SKILL.md` 13,798 → 14,129; `go.md` 8,965 → 9,476; `backend-error-validation` 8,0xx → 8,570; `backend-mysql` 6,650 → 7,272; `backend-standard/SKILL.md` → 13,683; `bootstrap.md` 4,534 → 6,375; `backend.md` 12,907 → 13,204; `agent-workflow` 8,236 → 8,510.
Not done: C13 (Grill threshold) and C5 (ponytail hook) stay yours; the v2 starter was compiled and vetted but not smoke-run (same code paths, `*fiber.Ctx` only); `GetUserIDAsInt` still logs through the injected logger (not the request logger) and still takes `h.logger`; the dental and dry-run projects keep their own copies.

### Applied: C5 (2026-11-27 16:20, decided "ทำ C5 + env")

- `agents-src/backend.md`, `frontend.md`, `mobile.md` rule 3: "Also read `ponytail`" removed; the short rule stays and gained the three pieces that were worth keeping from the skill (bug fix at the root after `rg` of every caller and moved code keeps its checks; `shortcut: <the limit>, <when to upgrade>` comment; the report ends with one `Skipped / Risk:` line). `contract.md` and `designer.md`: the ponytail read became a plain "reuse what the repo already has" sentence. No agent source mentions ponytail now; hosts regenerated (`--check` OK). The reviewer still reads `ponytail-review` sections 2 and 3 (code.md), unchanged. `skills/ponytail` stays in the plugin (nothing references it; removal is a release question).
- `~/.claude/settings.json` (the user's file, on their yes): `env.PONYTAIL_SUBAGENT_MATCHER = "^(general-purpose|Explore|Plan)$"`, so the ponytail plugin's `SubagentStart` hook injects only into generic agents; the main session keeps ponytail `full`. Applies to sessions started after the change.
- Check: a Haiku session in `dryrun-logging` launches one `laoitdev-workflow:backend` agent that reports whether the hook text is present and whether it sees the new definition (result recorded below when it arrives).
- Check result (Haiku session, one `laoitdev-workflow:backend` launch): no "PONYTAIL MODE ACTIVE" text and no hook ruleset in the agent's context (only the codebase-memory SubagentStart note); the definition no longer asks to read ponytail; the agent quoted the new "Smallest complete change" and "Skipped / Risk" sentences. C5 closed.

### Applied: C13 (2026-11-27 16:35, decided "ทำ C13 ต่อ")

- `skills/plan-contract/references/grill.md`: new "Light Grill" paragraph under "When it fires": a plain CRUD (no money, calculation, quota, multi-step flow, no role beyond who may call) asks one round of at most 3 questions, chosen only from: which spellings count as the same unique value (and whether inactive rows count), what a deactivated row may still do, and who may call (only with more than one role). Shape defaults the skills already state (trim, lengths, 422, 409, PUT replaces all, canonical id, `null` clears) are written as `Rule: ... (default from <skill>)` without asking; the user changes them at plan approval. The brief's last line becomes `Grill: fired (light); ...` and default rules do not count in N. Evidence line: dry-run 2 asked 6 questions for one unique field, 4 were defaults (Q3, Q4, Q6 and most of Q1).
- `skills/plan-be/SKILL.md` step 5a: one sentence pointing at the light Grill (plan-fe and plan-mobile already defer to step 5a and grill.md).
- Not changed: the full Grill's cap (3 rounds, 8 questions) and the "needs a named answer" rule for money, permission and state. Not verified by a run.

### Applied: C11 (2026-11-27 16:45, decided "Do C11")

- `skills/plan-fe/SKILL.md` step 4: when `03-be-done.md` exists, compare the design with the built backend before writing tasks (its Deviations and Contract change request sections, plus at most 5 `rg` calls over the backend's service and migration files for each state change the design describes) and write `Design vs backend:` lines in the header (`<item>: design says X, backend does Y, same|differs`); a `differs` line becomes an open question in `00-brief.md` and no task locks in either side before the user answers. Header field list in step 10 gained `Design vs backend` (`n/a: no 03-be-done.md` otherwise). Cost: one read of two done-file sections and up to 5 searches per plan.
- `modes/plan.md` check 1: requires the field for a `plan-fe` whose inputs include `03-be-done.md`, and that every `differs` line is in the brief's Open questions.
- Evidence: dental frontend notes 37 (cancelled slot Taken in design, freed by the backend; plan-fe task 11's `tests:` locked in the design side) and 45 (Bill lacked the refund fields the design showed). Not verified by a run.

### Applied: C12 (2026-11-27 16:55, decided "Do C12")

- `skills/plan-fe/SKILL.md` step 10: a plan with more than one screen ends with a `Wiring + build` task (`agent: frontend`, `review: no`, never merged) that owns the `shortcut:` links and redirects to routes built later (found with `rg -n 'shortcut:'`), the shell fixes later screens exposed, the dev-server-to-backend path (API base URL, dev proxy, `.env.example`) and a final `bun run build`; `done-when` names the shortcut search (only limits still true remain), the build, and the backend `/health` through the proxy or `not checked: backend not running`.
- `modes/plan.md` check 7 requires that task for a multi-screen frontend plan and check 11 never merges it.
- Evidence: dental frontend notes 24, 60, 65 and whole-plan review item 70(a) (six stale shortcut links, `/api` vs `/api/v1`, no dev proxy, shell focus under the bottom nav). Cost: one extra frontend task per multi-screen plan (about 0.3M weighted when it has no screen to render), which replaces a fix round of the whole-plan review. Not verified by a run.

## Frontend run 2 result (`dryrun-logging`, supplier registry UI, 4 screens + login, 11 tasks in 2 parts, Sonnet; measured 2026-11-27 19:40, same weights)

| agent | turns | 1-call | weighted |
|---|---|---|---|
| tasks 1–5, 7 (no screen) | 13–40 | 72–88% | 0.39–1.11M (avg 0.63M) |
| task 6 login + review + fix | 79+22 | 62% | 2.34M + 0.51M |
| task 8 list | 107 | 80% | 3.83M |
| task 9 create | 126 | 66% | 4.13M |
| task 10 detail + edit + toggle | 125 | 57% | 4.97M |
| task 11 Wiring + build (+ final fix round) | 88 | 76% | 2.45M |
| final whole-plan review | 47 | 81% | 1.54M |
| orchestrator | 98 | | 3.53M (13%) |
| **total** | 732 + 98 | 72% | **27.06M = 2.46M/task** |

- Baseline (dental frontend, no wave-2 text): 3.2M/task → −23%/task. Screen tasks still cost 6× a non-screen task (3.8M vs 0.63M); their tool counts (135–225 uses) are the visual + scenario loop, not reading. The Wiring task cost 2.45M, not the 0.3M I estimated (it rendered the shell at three widths for its fixes and absorbed the final fix round).
- Every wave-2 mechanism fired: header fields incl. `Design vs backend` (6 `same`, 1 `differs` → brief question → answered → task 10 built without a guess); light Grill (0 of its 3 questions needed, 6 `(default from <skill>)` rules written); `Wiring + build` last, not merged, found 9 `shortcut:` files (plan listed 7); one done file with `## Task N` and `### Fix round:`; two reviews with `fix`/`decision`/`note`, every listed skill named, reviewer ran throwaway checks and disproved a writer claim; visual loop named 320/375/1280; 358 tests, build green; `/health` `not checked: backend not running`; all 11 `frontend` agents without the ponytail hook, both `general-purpose` reviewers with it (as the matcher intends).
- 72 notes in `docs/handoffs/supplier-registry/test-notes-fe.md`.

## Group B3: from frontend run 2's 72 notes (not yet approved)

Text fixes the run proved wrong or missing. Smallest edit each; sizes grow by a sentence or two.
- B3-1 **Zod 4 (my L/B text was wrong, notes 7, 49):** `fallback(z.number(), 1).default(1)` loses the inferred type with Zod 4 + `@tanstack/zod-adapter`; the working form is `z.number().catch(1).default(1)`. Replace in `react-tanstack-router` line 69, `frontend-filter-pattern` lines 20/34/35/244, `feature-architecture` search-schema example. `.optional().catch(undefined)` stays. Also say `zodValidator` works with Zod 4 although the adapter's peer range says `zod ^3` (plan `Version gaps` wrote it as a risk).
- B3-2 **Grill for screens (notes 1, 9):** `plan-fe` step 8a and the light Grill contradict ("what the screen decides" vs "these three and nothing else"). One sentence in `grill.md` light form: a `plan-fe` may add up to 3 screen questions (where an action lives, confirm dialog, default list filter) when the design or brief does not say; still one round.
- B3-3 **Grill buttons (note 16):** `agent-workflow` §3 / `grill.md`: when the orchestrator offers buttons for Grill answers, each names the numbers it accepts ("ok Q1–Q4"), never "all recommendations"; the state-change rule then needs no second round.
- B3-4 **Frontend caps (notes 5, 11, 25, 34, 53, 61, 65; C8 now measured):** in `plan-fe` step 10 and `modes/plan.md` check 7: (a) the scaffold task of a new project is not held to the new-file cap (as backend already is); (b) test files do not count toward the new-file cap (the cap pushed a `DataTable` test out of task 4); (c) not counted as modified: a locale file that only gets keys, a barrel that only gets an export line, a test whose expected URL changes because the task adds a route; (d) the `Wiring + build` task is not held to the modified cap and its `files:` reads "every file `rg -n 'shortcut:'` returns at run time" (the plan-time list missed `login.tsx`). Keep 12/4 otherwise: tasks 8–10 still exceeded 4 by shared-code touches; reported, none silent.
- B3-5 **Plan header size (note 2):** `modes/plan.md` check 9 and `plan-fe`/`plan-be` step 10: "about 3 KB, not counting the `Design vs backend` and `Invariants` lines" (3.8 KB here with 7 + 9 lines).
- B3-6 **Git habit (notes 29, 35, 56, 64; 4 of 11 agents):** `backend.md`/`frontend.md`/`mobile.md` rule 5: "When the repo has no `.git` folder, run no git command at all, `git status` and `git diff` included (the host denies them and the denial costs a turn)."
- B3-7 **Test count (note 51; 98 tests for a 6-case `tests:` list):** agents' "Smallest complete change" rule gains one sentence: "Write the tests `tests:` names plus one per new branch; a larger sweep is a report line, not more tests."
- B3-8 **Lao theme defaults (notes 55, 60; four deviations across every screen from one undecided theme value):** `plan-fe` light-Grill defaults: when the brief's language includes Lao, write `Rule: Lao body text 16 px / line-height 160% everywhere, tables included; focus ring visible; primary text contrast ≥ 4.5:1 (default from frontend-theme-mui)` so agents have an approved rule instead of `Accepted: no` on every screen.
- B3-9 **Stale references found by the agents (notes 19, 21, 22, 24, 32, 37, 59, 67):** `react-standard/references/core-infrastructure.md`: Vite 8 `resolve.tsconfigPaths` instead of `vite-tsconfig-paths`, no `baseUrl` (TS 6), `i18next-browser-languagedetector` optional (read the saved language from storage), `LocalizationProvider` only with `@mui/x-date-pickers`; `storage-store.md`: store JSON always (a token `1e3` or `true` must stay a string); `frontend-theme-mui`: `mui-probe.sh` runs from the project root; `react-tanstack-router`: `@tanstack/router-plugin` has its own version line; `navigation-blocking.md`: router 1.170 `useBlocker` without `withResolver` shows nothing (use `withResolver` + own dialog); `material-react-table`: MRT ships no Lao locale, pass `localization` through `t()`; `frontend-i18n` invariant: framework default strings (router not-found, error component) count as user-visible and get a translated component.
- B3-10 **Page component file name (note 7):** `feature-architecture` and `react-tanstack-router`: the page component next to a route is `-<name>-page.tsx` (TanStack ignores `-` files); the root route uses an inline component (react-refresh rule).
- B3-11 **Done-file error codes (note 26):** `backend.md` step 5: the done file lists `Error codes used:`; `plan-fe` step 4 reads that line too (the brief missed `INTERNAL_ERROR`).
- B3-12 **Plan review check 5 (note 10):** `modes/plan.md`: the role's own done file (`04-fe-done.md`, `03-be-done.md` in its own plan) may be missing at plan time when task 1 creates it.
- B3-13 **Small plan-text fixes (notes 4, 12, 17, 33, 70):** `touch:` limit is per file entry (same words in `plan-fe` and check 10); one optional header line `Blocked by: <questions> (tasks N–M)` instead of pending wording in three places; `touch:` lists i18n key groups, not keys (they go stale as earlier tasks add keys); `agent-workflow` resume cost "5–10K" → "far below a new agent (16K and 52K measured; grows with the agent's context)".
- Not changed (project-specific or a decision): token-only auth without a profile endpoint (note 8); 401 redirect as a page load because `core` may not import the router (notes 27, 66); plan ordering service-before-first-reader (note 40) → check 7 note only if you want it.

### Group C additions
- C14 **Barrels vs lean review (notes 25, 69, 72):** `feature-architecture` requires `index.ts` per folder; `ponytail-review` deletes code nothing imports; two barrels were built then deleted. Options: (a) `feature-architecture`: a barrel exists only once a file outside the folder imports from it (otherwise import the file directly); (b) `code.md`: a barrel a listed skill requires is not "unused code". I recommend (a): it also removes the cap conflict in note 25. Your call, it changes an architecture convention.
- C8 closes with B3-4 if approved.

### Applied: group B3 (2026-11-27 20:05, decided "Approve B3")

- B3-1: `react-tanstack-router/SKILL.md` (example + line 69: `.catch(d).default(d)`, no `fallback()` with Zod 4, `zodValidator` works despite the `zod ^3` peer range), `feature-architecture/SKILL.md` (line 213 + example), `frontend-filter-pattern/SKILL.md` (lines 20, 26–31, 244), `zod-schema/SKILL.md` line 179 and `references/troubleshooting.md` (section renamed; `fallback()` named as the type-losing form). `rg 'fallback\('` now hits only explanations of why not to use it (and the Next.js note that refers to it by name).
- B3-2, B3-3: `grill.md` light form lets `plan-fe` add up to 3 screen questions (step 8a) in the same round; method step 3 says reply buttons name the numbers they accept.
- B3-4: `plan-fe` step 10 caps (test files, locale key lines, barrel export lines, tests whose URL changes with a new route, page component not counted; scaffold not held to the new-file cap; Wiring not held to the modified cap; Wiring `files:` = every file the `shortcut:` search returns at run time) and `modes/plan.md` check 7 to match. C8 closed.
- B3-5: "about 3 KB, not counting `Design vs backend` and `Invariants`" in `plan-fe` step 10 and check 9; `plan-be` step 7 "not counting `Invariants`".
- B3-6: `agents-src/backend.md`, `frontend.md` rule 5: read-only git only when `.git` exists, otherwise no git command at all, not even at the end of a shell line; `mobile.md` gained the same sentence. Hosts regenerated, `--check` OK.
- B3-7: rule 3 of the three agents: "Write the tests `tests:` names plus one per new branch; a larger sweep is a report line, not more tests."
- B3-8: `plan-fe` 8a writes the Lao theme rule (16 px / 160%, tables included; focus ring; 4.5:1) as `(default from ux-heuristics)` when the brief's languages include Lao.
- B3-9: `react-standard/SKILL.md` line 34 and `references/core-infrastructure.md` (Vite 8 `resolve.tsconfigPaths`, no `baseUrl`, detector optional, `LocalizationProvider` only with `@mui/x-date-pickers`); `storage-store.md` (JSON always); `frontend-theme-mui` (`mui-probe.sh` absolute path); `navigation-blocking.md` (1.170 blocks silently without `withResolver`); `material-react-table` (no Lao locale, `localization` through `t()`); `frontend-i18n` invariant (framework default strings). The `@tanstack/router-plugin` version line was plan text, not skill text: nothing to change.
- B3-10: `feature-architecture` line 45 and the `react-tanstack-router` list-page example: page component in `-<name>-page.tsx`, root route inline.
- B3-11: `backend.md` done-file template gained `## Error codes used`; `plan-fe` step 4 reads it.
- B3-12: check 5 exempts the plan's own done file that task 1 creates.
- B3-13: `touch:` "about 200 characters per file entry, not per task" (`plan-fe`, `plan-be`); `plan-fe` header line `Blocked by:` while Grill answers are pending; i18n keys as a group in `touch:`; `agent-workflow` resume cost "16K and 52K measured".
- Sizes: `plan-fe` 20,4xx → 21,736; `plan-be` 17,015 → 17,328; `modes/plan.md` → 7,759; `grill.md` → 5,774; `react-tanstack-router` → 11,933; `frontend.md` → 19,195; `backend.md` → 13,928.
- Not done: C14 (barrels vs lean review) stays yours; `plan-mobile` keeps "about 3 KB" unchanged (no `Design vs backend` there); none of B3 is verified by a run. The frontend test session was still running tasks 12–15 while these files changed, so its later agents read the new text (no half-written file: every edit is one atomic write).

### Applied: C14 (2026-11-28, decided "(a) barrel เมื่อมีคน import")

- `skills/feature-architecture/SKILL.md`: new Core Invariant "A barrel (`index.ts`) exists only once a file outside its folder imports from it; until then, import the file directly"; the tree comments on `components/index.ts`, `hooks/index.ts` and the feature-root `index.ts`, the two barrel sections and the checklist line say the same. `feature-architecture` line 42 still lists `index.ts` as an allowed file (it is, when imported). No change to `ponytail-review`, `code.md` or the plan-fe caps (a barrel that only gets an export line stays uncounted). Not verified by a run.

## Frontend run 2, part 3 result (tasks 12–15 from the user's 10 decisions; measured 2026-11-28, same weights)

| agent | turns | weighted |
|---|---|---|
| task 12 shell logout (+2 fix rounds) | 65 | 1.78M |
| task 13 token check + show/hide (`review: yes`) + review | 83 + 33 | 3.25M + 1.14M |
| task 14 leave-unsaved-form warning | 137 | 4.52M |
| task 15 theme and tap targets (+ fix round, 31 screenshots) | 150 | 5.45M |
| follow-up review of 12, 14, 15 | 36 | 1.01M |
| orchestrator (part 3 share) | 38 | 3.34M |
| **part 3** | | **20.5M = 5.1M/task** |
| **whole run (15 tasks, 4 reviews, 8 resumes)** | 1,236 + 136 | **47.5M = 3.17M/task**, single-call 71% |

- Part 3 cost twice the main run per task: three of four tasks rewrote shared code across every screen (theme, logout, blocker) and each rendered all screens at three widths. The theme task alone (5.45M) closed four deviations that had cost an `Accepted: no` report on every screen; B3-8 moves that decision to the plan so the next run never needs the task.
- B3 evidence from tasks 13–15 (started after the B3 edits): no agent touched git (task 12, started before, ran `git status` once more); `useBlocker` + `withResolver` was built with a dialog as the new `navigation-blocking.md` says. Not evidence yet: the cap, test-count and barrel rules (no new screen task ran).
- 445 tests, typecheck, lint, build green; `04-fe-done.md` 15 task sections with fix rounds inside; `status` still `draft` (yours); backend never called (`not checked`).
- Notes 73–91 added to `test-notes-fe.md`.

## Group B4: from part 3's notes 73–91 (approved 2026-11-28)

- B4-1 **Tasks added after approval (notes 74, 91, 80):** `agent-workflow` §3: a user decision that needs new tasks goes into a new `-partN` file that passes `/review-standards plan` before it runs; a task that rewrites code every screen shares (theme, shell, auth, logout, a blocker) has `review: yes` by cost of failure, not only the listed categories. `plan-fe` and `plan-be` `review:` field text gains that sentence. Evidence: tasks 12, 14, 15 were `review: no`; the follow-up review found 2 Major defects in them.
- B4-2 **Layout routes (note 73):** `plan-fe` step 10 lint-forced files: `_layout.tsx` and `__root.tsx` count as routes too (`-layout-page.tsx`); task 12 drifted by 2 unplanned files.
- B4-3 **Tests under load (note 78):** agents' verification rule: a test that times out only under machine load is reported with the load figure and re-run, never fixed by editing timeouts in the repo; the orchestrator re-runs `verify:` itself before accepting.
- B4-4 **`ui-audit` gaps (notes 86, 89):** add to the visual-check script a scan for any text under the body size (buttons, ToggleButton, tooltip) and a focus-ring clip check (`overflow: hidden` parents, full-width MenuItem). Script change, needs a look at the script first.
- B4-5 **Router 1.170 facts (note 79):** `navigation-blocking.md`: `enableBeforeUnload` defaults to true (set false when a clean form must not ask on reload); `tanstack-form`: use `isDefaultValue`, not `isDirty`, for "unsaved changes" (`isDirty` stays true after typing the initial value back).
- B4-6 **Reviewer browser probe (note 77):** `code.md` speed rule: a throwaway check may use the browser pane for browser-dependent rules (header characters, focus behaviour).
- B4-7 **`tests:` names behaviour, not attributes (note 75):** `plan-fe` task format: `tests:` names the observable outcome ("the pressed state is announced"), not an attribute (`aria-pressed`), so an a11y-equivalent implementation is not a deviation.
- Not changed: `DialogProvider` primary side (note 81, project decision); the `/logout` route proposal (note 85, yours in the brief).

## Applied: group B4 (2026-11-28)

- B4-1: `skills/agent-workflow/SKILL.md` §3: a user decision that needs new tasks goes into a new `-partN` file that passes `/review-standards plan` first, never a task written only in the chat. `skills/plan-fe/SKILL.md` and `skills/plan-be/SKILL.md` `review:` field: `yes` also for a task that rewrites shared code (frontend: theme, app shell, auth or logout, a navigation blocker; backend: middleware, error handler, auth, database layer), "the cost of a defect there, not the task's category, decides". `plan-mobile` not changed (not in B4). `modes/plan.md` has no check on `review:` categories, so nothing added there.
- B4-2: `plan-fe` step 10 lint-forced files now say `_layout.tsx` included (`-layout-page.tsx`); `skills/feature-architecture/SKILL.md` line 46 says the same. **Deviation from the B4 text:** `__root.tsx` stays inline, as feature-architecture already said and as the dry run built it (`frontend/src/routes/__root.tsx` has no page file; only `_layout.tsx` got `-layout-page.tsx`, note 73).
- B4-3: `agents-src/frontend.md`, `backend.md`, `mobile.md` rule 6: a timeout-only failure under load (`uptime`) is re-run and reported with the load figure and both results, never fixed by raising a timeout in the repo. `agent-workflow` §4: the orchestrator re-runs `verify:` itself before accepting such a report. Hosts regenerated, `--check` OK.
- B4-4: `skills/ui-audit/SKILL.md`: new step 2b (text under the body size, with tooltips and menus open; the ToggleButton case), step 5 gains the clipped-ring check (ancestor with `overflow` not `visible` within ring width), two snippets added (both pass `node --check`). `agents-src/frontend.md` 6a.5 and the `Visual check` template line list the two new checks. Size 7.5 KB.
- B4-5: `react-tanstack-router/references/navigation-blocking.md`: examples use `!s.isDefaultValue` and `enableBeforeUnload: () => hasChanges`; one sentence says why not `isDirty`; the options table says `true` asks on every reload without calling `shouldBlockFn`. `skills/tanstack-form/SKILL.md` section 6 table: new row for "unsaved changes" → `isDefaultValue`.
- B4-6: `skills/review-standards/SKILL.md` speed rule 1: the throwaway check may use the browser pane for browser-dependent rules (header characters, focus behaviour); "three real findings" instead of "two real bugs". `modes/code.md` had no such sentence, so nothing changed there.
- B4-7: `plan-fe` task format `tests:`: names the behaviour a user or assistive tech observes, never an attribute or implementation (`aria-pressed`), so an equivalent implementation is not a deviation.
- Not verified: no new run exercised any B4 rule yet; the ui-audit snippets were only syntax-checked, not run in a page.

## Applied: group C decisions (2026-11-28, decided "ตามที่แนะนำ ทั้งหมด")

- C9 **forbid `core/` → `features/`:** `react-standard/references/core-infrastructure.md` `router.context.ts` now defines `User` itself (comment says `features/auth` imports it from here) instead of importing from `features/auth/types`; the paragraph below says route files may import features, `core/` never does, and the token read in `axios.config.ts` already uses `storageCache` (checked: lines 227–251). `feature-architecture` Core Invariants gains the same rule. The other `features/` import (line 310) is in `__root.tsx`, a route file, so it stays.
- C10 **dev test tooling:** `plan-fe` step 10: when `package.json` lacks what `tests:` needs, the scaffold task (else the first task with tests) lists `package.json` in `files:` with `touch: devDependencies: +vitest, +jsdom` so the user approves with the plan; a production dependency is always an open question. `agents-src/frontend.md` step 6: add a dependency only when `touch:` names it, otherwise an `Open questions` item. `plan-be` not changed (Go test tooling is the standard library).
- C2 **money endpoints of one family:** `plan-be` step 7: two money, permission or security endpoints of one family are one slice with one `review: yes`; the 2-endpoint cap applies, the merge rule does not.
- C6 **large fix round:** `agent-workflow` §4b: a fix round that changes more than 4 production files or any file outside the reviewed task's `files:` gets one more `/review-standards code` over the files it changed instead of a re-check by eye.
- C3, C4, C7 **closed, no change:** C3 is covered by `code.md` (a finding that changes an endpoint is reported as a missing `Contract change request`) and §4 (the user decides); C4 keeps the merge conditions as they are, no turn cap; C7 is covered by B4-1 (`-partN` with plan review) and `delta.md`.
- D **done (2026-11-28, "ทำ D เลย"):** `~/.claude/CLAUDE.md`: the `@~/.cursor/rules/agent-workflow.mdc` import is gone and the Agent workflow paragraph points at the plugin's `agent-workflow` skill instead of `~/.claude/commands` and `~/.claude/agents` (the `codebase-memory-mcp.mdc` import stays). `~/.claude/agents/`: the five copies that shadowed the plugin's agents (`backend`, `contract`, `designer`, `frontend`, `mobile`) moved to `~/.claude/agents-old-20261128/`, nothing deleted; the three `codebase-memory*` agents stay. `~/.claude/commands/` and `~/.cursor/` untouched. Takes effect in new sessions only. **Reverted by the user minutes later:** the five files are back in `~/.claude/agents/` (the empty backup folder remains), so the duplicate `frontend` agent type (note 2) still exists beside the plugin's; only the `CLAUDE.md` change stands.
- Hosts regenerated, `--check` OK. Not verified: no run has used the new text.

## Applied: three small items (2026-11-28, "ทำงานเล็กในปลั๊กอินที่ผมทำได้เลย")

- B27 **checked against the installed rule, then fixed:** `eslint-plugin-react-hooks` 7.1.1 (`dryrun-logging/frontend`, via `eslint --stdin`) rejects `createOnSubmitInvalidFocusHandler(() => formRef.current)` with `react-hooks/refs` ("Passing a ref to a function may read its value during render"); passing the ref object fails the same way; `onSubmitInvalid: () => focusFirstInvalidField(formRef.current)` passes. `skills/tanstack-form/SKILL.md` line 76 and `references/focus-management.md` now use that shape, drop `createOnSubmitInvalidFocusHandler` (the plugin never shipped its source), say why in one sentence, and say the util is created in `src/shared/utils/` when the project has none. The dry run's agent solved it differently (`formApi.getFieldMeta` per field); not adopted.
- `GetUserIDAsInt` / `GetUserIDAsString` (`assets/internal/utils/context.go` and the `v3/` copy) take only the Fiber context and warn through `Logger(c.UserContext())` (v3: `c.Context()`), so the line carries `request_id`; `zap` import gone. Callers updated: `backend-standard/SKILL.md` line 191, `backend-crud/references/user-get.md`, `user-create.md`. Both starter copies pass `go vet` in a scratch module (`{module}` → `starter`, `db_postgres.go` removed because a project keeps one of the two `Connect` files).
- `v2.md` / `v3.md`: read in full; neither mentions `Recover`, `HandleError`, `ErrorHandler` or `zap.Error`, so nothing to fix. Item closed.
- Not verified: the new `onSubmitInvalid` shape was linted, not run in a form; the `go vet` module used today's newest dependency versions, not a project's `go.sum`.

## W2b measurement (2026-11-28; scripts `w2b.py`, `w2b_skills.py`, `w2b_probe.py` in the session scratchpad; 89 writer runs: backend 52, frontend 37, designer 1, from dental, dryrun-logging, dryrun-supplies; same weights)

Method: section inventory of the six files; per run, the skill files Read (deduplicated by tool_use id, since the jsonl repeats a streamed message several times: a first pass without that showed "35% re-reads" and "1.58x Read overhead", both artifacts) and the `references/` opened after them; per section, fingerprints (code spans and identifiers unique to the section) searched in what the agent wrote (its text, Edit/Write/Bash inputs), then a hand-picked probe for the sections the fingerprints could not judge.

**Cost share of skill text** (tokens × 1.25 once + 0.1 per later turn, against the run's weighted total):

| role | runs | skill chars read per run | weighted cost of that text | share |
|---|---|---|---|---|
| backend | 52 | 40K | 2.23M of 45.27M | 4.9% |
| frontend | 37 | 97K | 8.37M of 86.70M | 9.7% |

No agent read the same skill file twice in a run; Read output equals the raw file size. Frontend top files: `feature-architecture` 1.18M (33 runs), `react-standard` 0.87M, `tanstack-form` 0.79M (15), `frontend-i18n` 0.64M, `frontend-theme-mui` 0.63M, `react-tanstack-router` 0.60M, `tanstack-query` 0.59M, `frontend-standard` 0.54M, `zod-schema` 0.46M, `ui-audit` 0.36M. Backend: `backend-standard` 0.51M (39 runs), `structured-logging` 0.38M (24), `backend-request-response` 0.33M (24), `backend-error-validation` 0.23M, `backend-crud` 0.23M (20).

**Pointers to references:** `backend-standard` → `v3.md` opened in 33 of 39 runs (works). `structured-logging` references (`go.md`, `examples.md`, `typescript.md`) opened in 0 of 24; `backend-crud` references (five `user-*.md`, `custom-types-example.md`, `refactoring-pattern.md`) opened in 0 of 20; `backend-request-response` has none. Moving text into references of those two skills would move it where no run has looked so far.

**Sections with no trace in any run** (fingerprints and probe both zero):

| file | section | chars | note |
|---|---|---|---|
| `structured-logging` | Message discipline | 1.4K | no run wrote the taught message forms |
| `structured-logging` | Deliberately out of scope | 1.1K | no tracing/metrics words in any run |
| `structured-logging` | Redaction and PII | 1.1K | 3 of 17 post-rewrite runs touched redaction (low, not zero) |
| `backend-request-response` | Entity models & tags | 0.9K | no `db:"` tag or `json:"-"` in any run |
| `backend-crud` | Reducing duplication, Examples | 0.45K | the Examples section points at the references nobody opened |

Sections the fingerprints called zero but the probe shows in use (false negatives, keep): `structured-logging` Levels, Errors (`ErrField` in 9 of 17 post-rewrite runs), Request ID; `backend-standard` The three layers, Testing; `backend-crud` Nested-object scanning (11 of 35 dental runs), Update, Delete; `backend-request-response` camelCase, Custom types. `agents-src/frontend.md` and `designer.md`: most sections have no fingerprint (rules in prose), so this method cannot judge them; the visual loop (step 6a, 3.9K) shows in 27 of 37 runs.

**Conclusion:** moving the five zero-trace sections (about 5K chars of the 48K in the four backend skills) saves roughly 0.1M over the 52 runs, under 0.3% of a backend task; the W2b hypothesis "big backend skills are the lever" does not hold. The frontend skill set per task (97K chars, 9.7%) is twice the backend's and is where a cut would show; the same per-section measurement on `feature-architecture`, `react-standard` and `tanstack-form` is one more script run, not done yet. Skills stay as they are until then.

### W2b frontend measurement (2026-11-28; `w2b_fe.py`, `w2b_probe_fe.py`; 37 frontend runs: dental 22, dryrun-logging 15)

Ten skills, 90 sections. Fingerprints plus a hand probe for the sections the fingerprints could not judge. Sections with a trace in most runs that read the skill: nearly all. The exceptions:

| skill | section | chars | used / runs that read it | verdict |
|---|---|---|---|---|
| `tanstack-form` | 7. Form Composition | 5.3K | 4/15 | overlaps `references/form-composition.md` (7.7K; 17 of its 49 long lines are identical, same decision guide and the same three APIs); the reference was opened in 7/15 runs |
| `tanstack-form` | 4. Nested & Array Fields | 0.6K | 0/15 | no array form in any test feature; feature-dependent, keep |
| `tanstack-form` | 5. Field Listeners | 0.4K | 1/15 | same |
| `tanstack-query` | Route Loader Prefetch | 0.5K | 2/22 | small, keep |
| `react-standard` | Project Setup, Tech Stack | 1.0K | 3/33 each | scaffold tasks only (1–2 per project), keep |
| `frontend-standard` | Two Axes, Dispatch Table | 1.1K | 0/33 by probe | a MUI project leaves no shadcn or Next.js trace, so absence proves nothing |

Used despite a zero fingerprint (probe): `feature-architecture` folder layout 31/33 and route-file placement 18/33; `react-standard` Imports 28/33; `frontend-i18n` Core Invariants 23/27 and `<Trans>` 7/10 in dryrun-logging; `frontend-theme-mui` Installation 22/33; `tanstack-query` Query Keys 13/22, mutations 13/22; `ui-audit` steps 3–7 19/22; `zod-schema` rename table 7/15.

**Conclusion for W2b as a whole:** the skills are read whole and most sections leave a trace, so there is no large unused body to move; the only material duplicate is `tanstack-form` §7 against its own reference. Proposed (not applied): cut §7 to its decision table and short rule (about 1K), leaving the three code sub-sections to `references/form-composition.md`, which the skill already points at. Saving: about 1K tokens per form task, well under 0.5%; the reason to do it is one copy instead of two, not cost. Everything else in W2b closes with no change. The frontend cost lever is turns and screenshots (a screen task 3.8M vs non-screen 0.63M in run 2), not skill text.

### Applied: W2b closed (2026-11-28, "ย่อ §7 แล้วปิด")

- `skills/tanstack-form/SKILL.md` §7 keeps the decision table and the short rule, then one paragraph that names what `references/form-composition.md` and `references/form-groups.md` hold; the three code sub-sections (`withForm`, `withFieldGroup`, context fallbacks) are gone from SKILL.md. Size 18,854 → 15,164. Checked first that every rule of the cut text exists in the reference (module-level definition, type-only `defaultValues`, named `function Render`, `group` vs `group.form` stores, no validators on a field group, `fields` mapping, the untyped-context warning); the one thing the reference lacked, the `form.FormGroup` row of the decision guide, was added to it.
- W2b is closed: no other skill text moves. The measurement scripts stay in the session scratchpad only.

## Group S: security (not yet approved; written 2026-11-28 after the plugin assessment)

Finding: the contract already says who may call each endpoint (`Who:`), the Grill asks about permission, and `review: yes` covers permission tasks, but no text turns `Who:` into code and no reviewer checks it. CORS, security headers, dependency audit and the Auth stub have no rule anywhere. Rule of placement: nothing goes into `agents-src/*.md` (system prompt, every turn) or `agent-workflow` (every session); every item below is read once per review, once per plan, or only by the task it concerns.

| # | File | Change | Why | Cost |
|---|---|---|---|---|
| S1 | `skills/review-standards/modes/code.md` step 4, inside "For a backend (Go) diff only:" | Add: "every endpoint whose `Who:` line in `02-contract.md` names a role or `own` is enforced in the diff: a role check in middleware or at the top of the handler, or the caller's id (`utils.GetUserIDAsInt`) in the query's WHERE for `own`; a row fetched or changed by id alone where the contract says `own` is a blocker (IDOR). No log line of the diff carries a token, password, secret or whole body." | the only place that can catch a missing owner filter | ~450 chars, read once per review |
| S2 | `skills/backend-standard/SKILL.md` "Layer-boundary smells" table (the row `Raw err / SQL text returned to client` is at line 241) | One row: `Row read or changed by id alone where the contract's Who: says own \| IDOR: any caller reaches any row \| Owner id from utils.GetUserIDAsInt in the WHERE (or a role check in middleware)` | the backend agent already reports every row of this table in its Standards check, so no agent text changes | ~160 chars per backend task |
| S3 | `agents-src/contract.md` template line `- Who:` | `- Who: <roles that may call it, plus `own` when a caller reaches only rows they own; from the brief or the project's role source, or `unknown` under Open questions>`; rebuild hosts | gives S1 and S2 one precise word to look for | +60 chars, one contract run per feature |
| S4 | `skills/backend-standard/assets/cmd/api/main.go`, `assets/v3/cmd/api/main.go`, `assets/internal/config/config.go` (shared by v3), `skills/backend-standard/SKILL.md` "Middleware order" block | After `Recover()`: `app.Use(helmet.New())` and `app.Use(cors.New(cors.Config{AllowOrigins: cfg.CORSAllowOrigins}))` (v2, comma string) / `AllowOrigins: strings.Split(cfg.CORSAllowOrigins, ",")` (v3, `[]string`); config gets `CORSAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173")` with a comment that production sets the real origin; the SKILL.md block gets the two lines with a one-line reason | a SPA on another origin cannot call the API without CORS, and the headers cost nothing | code only: 0 tokens at run time; 2 lines in the block |
| S5 | `skills/plan-be/SKILL.md` step 3 (line 18, scaffold sentence); `skills/plan-fe/SKILL.md` step 10 after the **Test tooling** paragraph | plan-be: "The scaffold task's `done-when` also runs `go run golang.org/x/vuln/cmd/govulncheck@latest ./...`; a finding is an `Open questions` line, never an upgrade the task does by itself." plan-fe: "The scaffold task's `done-when` also runs `bun audit`; a finding is an `Open questions` line, never an upgrade." | once per project, the one moment the dependency set is chosen | ~200 chars each, read by the planner only |
| S6 | `skills/plan-fe/SKILL.md` step 10, the `Wiring + build` sentence, after "(API base URL, dev proxy, `.env.example` ...)" | Add: "and, when `AGENTS.md` has a backend role, one real request: start the backend (`go run ./cmd/api`, stopped before the task ends), `curl` the list endpoint of the first screen through the dev proxy or base URL, and compare the response fields with `02-contract.md`; a mismatch is a `Contract change request`, not a fix; if the backend cannot start here (no database), the done file says `not checked: <reason>`. No screenshot." | the only step where frontend and backend meet before the user tries it | ~400 chars read by the planner; one curl at run time |
| S7 | `skills/plan-be/SKILL.md` step 3 (same sentence as S5) | "The scaffold task's `done-when` lists under `Open questions`: `middleware.Auth is a stub (accepts any token); real verification is a separate task`." | the stub is documented in code but nobody carries it to the user | ~150 chars |
| S8 | `skills/react-standard/references/core-infrastructure.md`, axios section (line ~236) | One sentence: "The access token lives in localStorage: the standard for the internal apps this plugin targets. A public app needs httpOnly cookies instead, recorded as a project `conventions:` line." | records a decision that today is implicit | ~200 chars in a reference, read only when opened |

Not in S (decided against, with the reason): a separate `security` skill (it would be listed in many tasks and read every time); a `security` review mode (a second reviewer run doubles the review cost; S1 folds the checks into the one reviewer); rate limiting and idempotency keys (the Grill already asks "what happens on a double submit" and `probe:` covers locks; a rule needs a real case first); a `backend-auth` skill (login, JWT, refresh, bcrypt): worth writing, but as an on-demand skill after a project needs it, when its text can be checked against real code.

Verify after applying: `bash tools/check-plugin.sh`; `bash tools/build-hosts.sh` then `--check` (S3); for S4 copy both starters into the scratch `gocheck-v2` / `gocheck-v3` modules, `go build ./... && go vet ./...`, and one `app.Test` on the v3 copy: a GET with `Origin: http://localhost:5173` answers with `Access-Control-Allow-Origin` and the helmet headers (`X-Content-Type-Options: nosniff`), a GET with another origin gets no allow header. Dry-run 3 exercises S1, S2, S5, S6, S7 for real.

Risk: S4 changes files every new project copies; an existing project is untouched. S6 adds one backend start to the frontend run; if a database is needed and absent the task records `not checked`, which is the honest outcome. S1 adds one more thing the reviewer must read in the contract; the reviewer already receives `02-contract.md` in its brief, so no new read.

### Applied: group S (2026-11-28, decided "Approve S")

- S1 `skills/review-standards/modes/code.md` step 4, backend part: `Who:` role or `own` must be enforced (role check, or owner id in the WHERE); id-only access where the contract says `own` is a blocker (IDOR); no token, password, secret or whole body in a log line of the diff.
- S2 `skills/backend-standard/SKILL.md` Layer-boundary smells: new IDOR row (the backend agent's Standards check already reports every row). Middleware order block: `helmet.New()` and `cors.New(...)` lines.
- S3 `agents-src/contract.md` `- Who:` gains `own`; hosts rebuilt, `--check` OK.
- S4 starters: `assets/cmd/api/main.go` (v2, `AllowOrigins: cfg.CORSAllowOrigins`), `assets/v3/cmd/api/main.go` (v3, `strings.Split(...)`), `assets/internal/config/config.go` (`CORSAllowOrigins` from `CORS_ALLOW_ORIGINS`, default `http://localhost:5173`). Verified: both copies `go build && go vet` in the scratch modules (Fiber v2.52.16, v3.7.0); `app.Test` on both: allowed origin gets `Access-Control-Allow-Origin`, another origin gets none, preflight 204, `X-Content-Type-Options: nosniff`. Helmet also sets `Cross-Origin-Resource-Policy: same-origin`: fine for JSON fetched with CORS, but an API that serves images to an `<img>` on another origin must set helmet's `CrossOriginResourcePolicy: "cross-origin"` (project decision, not in the starter).
- S5 + S7 `skills/plan-be/SKILL.md` step 3: scaffold `done-when` runs `govulncheck` (finding = Open question) and lists the Auth stub as an Open question. S5 `skills/plan-fe/SKILL.md` step 10: scaffold `done-when` runs `bun audit`.
- S6 `skills/plan-fe/SKILL.md` step 10, Wiring + build task: one real request against the running backend when `AGENTS.md` has a backend role; mismatch = Contract change request; `not checked: <reason>` when the backend cannot start.
- S8 `skills/react-standard/references/core-infrastructure.md`: two comment lines above the axios request interceptor recording the localStorage token decision.
- `tools/check-plugin.sh` OK (61 skills). No env-var listing in the skill text names `CORS_ALLOW_ORIGINS` because none lists the other variables either; `config.go` is the one source.
- Not verified by a run: S1, S2, S5, S6, S7 wait for dry-run 3. `govulncheck` is not installed here, so `go run ...@latest` will download it on first use (network).

## Group A: `backend-auth` skill (not yet approved; written 2026-11-28)

Findings behind the plan: no auth skill exists in the plugin or in `~/.claude`, `~/.cursor`, `~/.agents` skills; the plan-be skill table has no auth row, so a login task gets no skill. The user's Go projects use two models: own login with `golang-jwt/jwt/v5` HS256 + bcrypt (amis-api, lcis-api, badminton, maemorai, loyalty-api) and an external IdP (Zitadel) verified through RS256 + JWKS with `MicahParks/keyfunc/v3` (zitadel-auth, laoitdev-internal-document, Jconnect). None rate-limits login; one (loyalty-api) has refresh tokens. The dental dry-run agent built a third model without a skill: a random token stored as SHA-256 in a `sessions` table, `RequireRoles`, a dummy-hash compare, no identifiers logged, a hand-written limiter (490-line test file). The frontend reference expects `/v1/auth/login`, `/v1/auth/profile`, a `/login` route and a bearer token. The starter's Auth stub sets `user_id` for `utils.GetUserIDAsInt` and adds `actor_id` to the request logger: every model must keep that contract. Libraries in the module cache: jwt/v5 5.3.1, x/crypto 0.59.0, keyfunc/v3 3.8.1; Fiber v2.52.16 and v3.7.0 both ship `middleware/limiter` (`Max`, `Expiration`, `KeyGenerator`, `LimitReached`).

Rule of placement: an on-demand skill listed only by auth tasks, with one reference per model; an auth task reads `SKILL.md` plus the one reference the plan picked, never all three. No change to `agents-src/backend.md` or `agent-workflow`.

### Files

| # | File | Contents | Size |
|---|---|---|---|
| A1 | `skills/backend-auth/SKILL.md` (new) | Frontmatter. **Applies to**: login, issuing or verifying tokens, password storage, a role gate, replacing the starter's Auth stub; not to `Who:` enforcement on ordinary endpoints (that is the IDOR row of `backend-standard`). **Decision table** (the plan picks one; the row goes into `Resolved stack` and the contract's `Auth:` line): organisation has an IdP (Zitadel, Keycloak) → `oidc-jwks.md`; internal app, logout need not revoke → `jwt-hs256.md`; logout or an admin's revoke must take effect at once, several devices per user, or money → `session-db.md`; long-lived public sessions (refresh tokens) → not covered, an Open question. **Three Grill questions** the plan asks when the feature includes login: is there an IdP already; must logout or revoke take effect at once; must a user stay signed in without logging in again. **Rules common to every model**: bcrypt `DefaultCost`, password 8 to 72 bytes (bcrypt's limit), unknown user and wrong password return one 401 text and take the same time (compare against a fixed dummy hash), the hash field is `json:"-"`, no password, hash, token or username in any log line (failure logs `login rejected` only; success logs the user id), secrets from env and the server refuses to start when `JWT_SECRET` is under 32 bytes, TTL from env, the middleware keeps the Locals contract (`user_id`, `role`) and adds `actor_id` to the request logger, `RequireRoles(roles...)` fails closed (missing role or empty list → 403), `limiter` on `POST /auth/login` at 10 per minute per client IP → 429 (Fiber's limiter; a hand-written one only when the task's `tests:` need a fake clock, as dental did), `GET /auth/profile` reads the user from the database so a role change applies at once. **Default endpoints** matching the frontend reference: `POST /auth/login`, `GET /auth/profile`, `POST /auth/logout` (JWT: client-side only, and the contract says so). **Tests the task must list**: both login failures give the same 401 body; expired token 401; token signed with another secret (or another key) 401; wrong role 403; 11th login attempt in a minute 429; no response carries a hash. **Standards check items** for the auth task. Pointers to the three references. | ~7.5K chars |
| A2 | `skills/backend-auth/references/jwt-hs256.md` (new) | `JWT_SECRET`, `TOKEN_TTL` in `config.go`; claims struct with `sub` (user id), `role` and `jwt.RegisteredClaims` only; `GenerateToken` and `ValidateToken` (reject any non-HMAC method, as amis-api does); `middleware.Auth(secret)` replacing the stub body with the same Locals and logger lines; v2 and v3 handler signatures; profile handler. | ~5K |
| A3 | `skills/backend-auth/references/session-db.md` (new) | migration `sessions(id, user_id, token_hash CHAR(64) UNIQUE, expires_at, created_at)` for MySQL and Postgres; token = 32 bytes `crypto/rand`, base64url; stored as SHA-256; service `Login`, `Authenticate`, `Logout` with sentinels `ErrInvalidCredentials`, `ErrInvalidToken`; middleware with a small `TokenVerifier` interface; expiry checked in the service; a sweep of expired rows. Taken from the dental dry-run code, which its tests already cover. | ~4.5K |
| A4 | `skills/backend-auth/references/oidc-jwks.md` (new) | `OIDC_ISSUER`, `OIDC_JWKS_URL`, `OIDC_AUDIENCE`; `keyfunc.NewDefaultCtx` once at startup; `jwt.Parse` with issuer and audience checks; mapping the IdP's claims to `user_id` and `role` Locals (role from the IdP claim or from a local `users` row keyed by `sub`); no password code. Taken from zitadel-auth. | ~3.5K |
| A5 | `skills/plan-be/SKILL.md` step 4 table, after the `typed errors, validation` row | `\| login, issuing or verifying tokens, password storage, a role gate, replacing the Auth stub \| `backend-auth/SKILL.md`, plus only the reference its decision table picks (list that path under `references:`) \|` | 1 row |
| A6 | `skills/plan-contract/references/grill.md` line 34 `- **Who:**` | Append: "When the feature includes login, also the three questions of `backend-auth` (an IdP already in use; logout or revoke at once; stay signed in)." | ~150 chars |
| A7 | `agents-src/contract.md` line 49 `- Auth:` | `- Auth: <how requests are authenticated: JWT HS256 \| session token \| OIDC (<issuer>), the model the plan picked, or `unknown` under Open questions>`; rebuild hosts | ~80 chars |
| A8 | `skills/backend-standard/references/bootstrap.md` lines 37, 51, 66 | The stub rows point at `backend-auth` ("replace with the model `backend-auth` picks") | ~60 chars |

Not in A (decided against): refresh tokens (one project uses them; the model is the most complex and needs a real case first), password reset and e-mail, 2FA, social login buttons, any frontend change (the React reference already holds the login flow and interceptor), a Flutter counterpart (plan-mobile has no auth row either; same decision later).

### Verify after applying

- `bash tools/check-plugin.sh`; `bash tools/build-hosts.sh` then `--check` (A7).
- Every Go listing of A2, A3 and A4 compiles: copy into the scratch `gocheck-v2` and `gocheck-v3` modules (`GOFLAGS=-mod=mod`, `GOPROXY=off`: every module is in the cache), `go build ./... && go vet ./...` on both Fiber majors.
- `app.Test` for A2 on both majors: login → 200 with a token; protected route without a token → 401; with the token → 200 and `GetUserIDAsInt` returns the id; wrong-role gate → 403; token signed with another secret → 401; expired token → 401; 11th login in one minute → 429.
- A3: the same sequence with an in-memory fake repository (no database), plus logout → the same token now gives 401.
- A4: an `httptest` JWKS server with a generated RSA key: a token it signed passes; one from another key fails; wrong issuer fails.
- `node --check` not needed (no JS). Dry-run 3 can include a login feature so the plan-be row, the Grill questions and the review run for real.

### Cost

An auth task reads `SKILL.md` (~1.9K tokens) and one reference (~1.2K): about 3.1K tokens × (1.25 + 0.1 × turns) ≈ 16K weighted units per auth task, one or two such tasks per project. Every other task pays nothing, provided plan-be lists the skill only in the A5 row's cases. Risk: the JWT model cannot revoke before expiry, so its contract must state that logout is client-side; the session model adds a migration, which already forces `review: yes` and `probe:`; the OIDC reference's test must not call a real IdP (local JWKS server).

### Applied: group A, `backend-auth` (2026-11-28, decided "Approve A")

- A1 `skills/backend-auth/SKILL.md` (12.7K; plan said ~7.5K): the extra is section 5, the shared code every model needs (models, `GetRole`/`BearerToken`, `RequireRoles`, `LoginLimiter`), moved here so an auth task reads one reference and nothing twice.
- A2 `references/jwt-hs256.md` (17.2K), A3 `references/session-db.md` (22.4K), A4 `references/oidc-jwks.md` (15.8K); plan said 3.5–5K each. Each holds the full listings (config lines, token helpers, middleware, service, handler, repository, routes) plus the test file that proves them, which is what the task's `tests:` line needs to copy. Cost per auth task is now about 7.7K tokens of skill text (SKILL + one reference) ≈ 40K weighted units, under 5% of a backend task; still zero for every other task.
- All listings are generated from code that was built, vetted and run with `app.Test` on both Fiber majors (scratch modules `a-{jwt,sess,oidc}-{v2,v3}`, Fiber v2.52.16 and v3.7.0, jwt/v5 5.3.1, x/crypto 0.59.0, keyfunc/v3 3.8.1, squirrel 1.5.4): login 200 and body shape, both login failures one body, 73-byte password 422, no token 401, token 200 with the right id, wrong role 403, right role 200, other secret/key 401, expired 401, 11th attempt 429, no hash in any body; session: logout then 401, raw token not stored; OIDC: wrong issuer, wrong audience, HS256 forgery 401, unknown subject 403, against an `httptest` JWKS server. Only the limiter's `msgp` dependency had to be downloaded.
- Starter: `assets/internal/errors/errors.go` (shared v2/v3) gains `CodeTooManyRequests` and `TooManyRequests()` for the login limiter; both scratch starters still vet. Not in the plan, needed by A2/A3.
- A5 plan-be table row; A6 grill `Who:` line; A7 contract `Auth:` line (hosts rebuilt, `--check` OK); A8 bootstrap lines 37, 51, 66.
- `tools/check-plugin.sh` OK (62 skills); `resolve-skill.sh backend-auth` resolves. README's skill count updated if it was stated.
- Design decisions recorded in the skill: role from the local row, not the IdP token (OIDC); service returns typed errors directly (no sentinel), handler only `HandleError`; expiry rule in the service (session); profile re-reads the row (all models).
- Not verified by a run: no agent has planned or built an auth task with this skill yet (dry-run 3). Not covered on purpose: refresh tokens, password reset, 2FA, social login, single logout, Flutter.

## Group P: `project-scaffold` stage (not yet approved; written 2026-11-28)

Findings behind the plan (dental dry-run): `plan-be.md` had 23 tasks in 5 part files; tasks 1–3 (scaffold, plumbing, errors/helpers) and 6 (auth) are not feature work but carried `inputs: 02-contract.md` and the feature caps. `plan-fe.md` tasks 1–5 (scaffold, core, theme/i18n, shared providers, shared form/table) plus 6 (login) and 7 (shell) are the same. The scaffold tasks only copy `backend-standard/assets/` (the plan still wrote `files:`/`touch:`/`read-also:` for every asset file, and the agent read `backend-standard` + `bootstrap.md` + `v3.md` to copy them). `test-notes-fe.md` 6: the FE scaffold's `done-when` could not include `build` because the root route was a later task. Project-level questions (auth model, DB, who creates accounts, languages) surfaced as `(skipped)` Open questions of the first feature's brief, and the contract assumed A13 (bearer token) by itself. `plan-mobile` has no scaffold path (it requires an existing Flutter base project), so mobile is out of P.

Shape: `/project-profile` → **`/project-scaffold`** (once per project, only for roles whose repo is empty) → `/plan-contract` → `/plan-be` → `/plan-fe`. The connector is `AGENTS.md`: the scaffold stage writes `Database:` and `conventions:` lines (`Auth:`, `Roles:`, `Frontend:`) that the plans and the contract already read. No new handoff format, no agent change, no reviewer mode change beyond one cap exemption. A role whose repo has a `go.mod` or `package.json` is never scaffolded (a half-built repo stays with the feature plans, so nothing is overwritten). Rule of placement: the new skill is read once per project; `plan-be`, `plan-fe` lose text; `agent-workflow` gains one line.

### Files

| # | File | Contents | Size |
|---|---|---|---|
| P1 | `skills/project-scaffold/SKILL.md` (new) | Frontmatter (name, description: "Set up the empty repos of a project once, before the first feature..."; triggers: `/project-scaffold`, "new project", "scaffold", "start the backend/frontend from scratch"). **Entry**: read `AGENTS.md` (missing → `/project-profile`); for each role under `repos:`, empty means backend without `go.mod`, frontend without `package.json`; a mobile role is not covered (say so); no empty role → "nothing to scaffold" and stop. **Step 1 questions**, one round, only for empty roles, worded like the Grill (`-> answer (from AGENTS.md / guess)`, "ok Q1–Q4" accepts): backend Q1 Fiber major (-> the newest the local Go runs, per `backend-standard` version router), Q2 database (-> `Database:` line, else mysql), Q3 the three questions of `backend-auth` §2 → the model, Q4 roles (-> admin, user); frontend Q5 UI library (-> role `stack:`, else MUI), Q6 languages (-> lo, en), Q7 backend base URL only when no backend role is in `repos:`. **Step 2** `AGENTS.md` lines the plan will add (shown in the plan header under `AGENTS.md lines`; approving the plan approves them; written before the first task runs): `Database:` if missing; under `conventions:` `Auth: HS256 JWT \| session token \| OIDC (<issuer>)`, `Roles: <list>`, `Frontend: <MUI \| shadcn>; languages: <list>`. **Step 3** write `docs/handoffs/project-scaffold/00-brief.md` (minimal, `status: draft`, `Resolved stack`, Goal, Scope = the answers) and `plan-scaffold.md` with the `plan-be`/`plan-fe` header fields and task blocks (same fields; `Execution: sub-agent`): BE-1 scaffold (bootstrap.md steps 1–8: module, config, logger, DB, errors, utils, middleware with the Auth stub, main with helmet + cors, routes, `/health`, `001_init.sql`; `tests: none: starter files copied`; `review: no`; `done-when`: `go build ./... && go vet ./... && go test ./...`, `govulncheck` (finding = Open question), `go run ./cmd/api` then `curl /health` → 200, stopped before the task ends; when P6 exists the task runs `tools/scaffold-be.sh` first and the agent only adds `go.mod`, tidies and verifies); BE-2 auth (`backend-auth` + the one reference the answers pick; `users` migration from `models.Account` with the `backend-mysql`/`backend-postgres` skill; replace the stub; `RequireRoles`; `LoginLimiter`; `tests:` the 8 tests of `backend-auth` §6; `review: yes`; `done-when`: tests pass, `curl` profile without a token → 401, `Standards check` of `backend-auth` passes); FE-1 scaffold + tooling (`bun create vite`, dependencies of `react-standard`/`frontend-theme-mui` or shadcn, vitest + jsdom as `touch: devDependencies`, `bun audit` in `done-when`; `review: no`); FE-2 core + theme + i18n (axios with Bearer from session storage and 401 handling, query client, router, root route, auth guard, theme, i18n with the languages; `tests:` the guard; `review: no`); FE-3 shared providers, form (`tanstack-form` bootstrap) and table (`DataTable`); `review: no`; FE-4 login screen, app shell (layout route, nav, empty home) and wiring (`.env.example`, dev proxy, `VITE_API_BASE_URL`; one real request: start the backend when the role is in `repos:`, `curl` or the browser hits `GET /api/v1/auth/profile` without a token → 401 proves the path; with a seeded user log in → 200; otherwise `not checked: <reason>`; `review: yes` (login)). A scaffold task is not held to the file caps (it copies starters): the plan header says `Caps: scaffold (file caps do not apply)`. A frontend-only project runs FE-1..FE-4 with Q7's base URL; a backend-only project runs BE-1..BE-2. **Step 4** `/review-standards plan`, show the plan path, stop; after approval the orchestrator writes the `AGENTS.md` lines, runs each task's agent as `agent-workflow` §3 says, `code` review on `review: yes` tasks and once over all, stops. The skill ends with: after this stage `/plan-be` and `/plan-fe` never add scaffold or auth-stub tasks; `backend-auth` is still listed by a feature task that adds a role gate. | ~7.5K chars |
| P2 | `skills/plan-be/SKILL.md` step 3 | Replace "If the repo has no `go.mod` or no `cmd/api` yet (a new project), also list the `backend-standard` bootstrap reference ... real verification is a separate task`." with "If the repo has no `go.mod` (a new project), stop and tell the user to run `/project-scaffold` first." Line 48 `review:`: drop "the scaffold task of a new project,". | −~450 chars |
| P3 | `skills/plan-fe/SKILL.md` step 1 and step 10 | Step 1: append "If the role's repo has no `package.json`, stop and tell the user to run `/project-scaffold` first." Step 10 **Test tooling**: "the scaffold task, or else the first task with `tests:`" → "the first task with `tests:`"; delete "The scaffold task's `done-when` also runs `bun audit`; a finding is an `Open questions` line, never an upgrade." The S6 real request of the `Wiring + build` task stays (it checks the feature's endpoint against the contract, not the scaffold). | −~150 chars |
| P4 | `skills/agent-workflow/SKILL.md` §1, after the `/project-profile` bullet | `- A role whose repo is empty (no `go.mod` or `package.json`): run `/project-scaffold` once, before `/plan-contract`; feature plans never contain scaffold tasks.` | +~150 chars (read every session: ~40 tokens cache write) |
| P5 | `agents-src/contract.md` line 49 `- Auth:` | "the model the plan picked from `backend-auth`" → "the `Auth:` line under `conventions:` in `AGENTS.md`"; rebuild hosts (`agents/`, `cursor/agents/`, `codex/agents/`) | ~0 |
| P6 | `tools/scaffold-be.sh` (new) | `scaffold-be.sh <target dir> <module path> <v2\|v3> <mysql\|postgres>`: copies `skills/backend-standard/assets/` into the target (v3: the `assets/v3/` files over the v2 ones), picks `db.go`/`db_postgres.go` and `001_init.sql`/`001_init_postgres.sql`, replaces `{module}` with the module path, refuses a target that already has `go.mod`, prints the `go mod init` + `go get` line from `bootstrap.md` step 1 as next steps; runs no `go` command itself. Bash only, ~45 lines. Referenced from P1 (BE-1) and `bootstrap.md` line 28 ("Copy into the new project..." gains "or run `tools/scaffold-be.sh`"). | ~1.8K chars |
| P7 | `skills/project-profile/SKILL.md` step 6, end | One sentence: "When a role's `path` has no `go.mod` or `package.json`, end with: next run `/project-scaffold`." | +~110 chars |
| P8 | `skills/review-standards/modes/plan.md` check 11 (caps) | Append "(a `plan-scaffold.md` task that copies starter files is exempt from the file caps; its header says `Caps: scaffold`)". | +~110 chars |
| P9 | `README.md` | "(62 skills in total)" → 63; add `project-scaffold` next to `project-profile` in the commands table if one lists it. | ~0 |

Not in P (decided against): a Flutter scaffold (the Flutter base is an existing project, `plan-mobile` already requires it); a `scaffold-fe.sh` (the React starter code lives in `references/*.md`, not in asset files; extracting it is its own group); seeding an admin user (a project decision; FE-4 reports `not checked` when no user exists); a new handoff format or a `scaffold-done.md` (the agents' `03-be-done.md`/`04-fe-done.md` under `docs/handoffs/project-scaffold/` are the record); moving S6 out of `plan-fe`.

### Verify after applying

- `bash tools/check-plugin.sh` (63 skills); `bash tools/build-hosts.sh` then `--check` (P5); `claude plugin validate .` (author/license warnings only).
- P6: run the script for all four combinations into the scratchpad, add `go.mod` as the printed next step says (`GOFLAGS=-mod=mod`, network for the first `go mod tidy`), `go build ./... && go vet ./...` on each; a target with `go.mod` → exit 1 and no files written; `grep -r '{module}'` finds nothing in the output.
- P2/P3: `grep -n "scaffold\|bootstrap" skills/plan-be/SKILL.md skills/plan-fe/SKILL.md` shows only the `/project-scaffold` stop sentences and the `tanstack-form` bootstrap row (P3 keeps it: it is a feature-time shared file).
- P1 against `modes/plan.md`: every task block has the fields check 3 lists; `inputs: 00-brief.md` only (check 5 allows it); check 11 passes through P8.
- Not verified until dry-run 3: the skill running end to end (questions, `AGENTS.md` lines, 6 agent runs, login round-trip). Dry-run 3 starts with `/project-profile` → `/project-scaffold` → one feature.

### Cost

Existing projects: unchanged, except `plan-be`/`plan-fe` are ~600 chars shorter per plan (~150 tokens) and `agent-workflow` ~150 chars longer per session (~40 tokens). New project: the first feature's plans lose 3–4 backend and 6–7 frontend tasks; the scaffold stage reads P1 once (~1.9K tokens) and, with P6, the backend scaffold costs one short agent run instead of three runs that each read `backend-standard` + `bootstrap.md` + a Fiber reference (~12K tokens of input each).

### Applied: group P, `project-scaffold` (2026-11-28, decided "Approve P")

- P1 `skills/project-scaffold/SKILL.md` written (12.1K chars; plan said ~7.5K: the six task blocks carry their `files:`, `tests:` and `done-when` in full so the plan writer copies rather than invents). Q3 gained "who creates the first user" (seed or IdP); BE-1 took over the `probe: yes`, log-line and shutdown/timeouts `done-when` that `plan-be` step 7 used to give the scaffold task.
- P2 `plan-be`: step 3 stop sentence; step 6a lost the "new project with no code yet" sentence; step 7 lost the scaffold cap clause and the whole scaffold `review: yes`/`probe: yes` sentence (moved to P1); line 48 `review:` lost "the scaffold task of a new project". 18,341 → 16,741 chars.
- P3 `plan-fe`: step 1 stop sentence; step 10 lost "the scaffold task, or else", the `bun audit` sentence and the scaffold new-file cap clause (one more than planned). 23,236 → 23,212 chars.
- P4 `agent-workflow` §1 one bullet (+161 chars). P5 `agents-src/contract.md` `Auth:` reads `conventions:`; hosts rebuilt, `--check` OK (Codex agents are `.toml`, so the grep count covered Claude and Cursor copies). P7 `project-profile` step 6 sentence. P8 `modes/plan.md`: the three "scaffold task of a new project" mentions (caps, probe) now read "a scaffold task of `plan-scaffold.md` (header `Caps: scaffold`)". P9 README: 63 skills, `project-scaffold` in the plan-skills row. `bootstrap.md` line 28 names the script.
- P6 `tools/scaffold-be.sh` (2.6K, executable): copies 15 files for each of v2/v3 × mysql/postgres into the session scratchpad (`p6b/`), `{module}` replaced everywhere, `go mod init` + `go get` + `go build ./... && go vet ./...` pass on all four (network allowed for the module downloads); a target with `go.mod` exits 1 without writing; a bad major exits 2 and creates nothing.
- Checks: `check-plugin.sh` OK (63 skills); `claude plugin validate .` passes with the usual author/license warnings; every skill and reference path P1 names exists.
- Not verified: the stage end to end (questions, `AGENTS.md` lines, six agent runs, login round-trip, `review-standards plan` on a real `plan-scaffold.md`); `bun create vite` inside an agent run. Both wait for dry-run 3, which starts with `/project-profile` → `/project-scaffold` → one feature.

## Group U: UI style decided at scaffold time (not yet approved; written 2026-11-28)

What exists: `ui-design` §1 picks a **Personality** row (Work tool, Back office, Customer app, Self-serve, Official service) per feature from `Domain:`, `Sector:` and the role's `note:`; it decides density and tone, not a visual style. `frontend-design` gives aesthetic direction only for brand-facing screens or a project with no design system. `frontend-theme-mui` ships a "starter palette, not a rule"; nothing picks the project's look once, so the dental run took the MUI defaults and re-derived the Personality in every `01-design.md`. The user's list (uistyleguide.com and others) names three families: clean and functional (Minimalism/Swiss, Flat, Material, Bento, Dark mode), depth and tactile (Skeuomorphism, Neumorphism, Glassmorphism, Claymorphism), bold and experimental (Brutalism, Maximalism, Retro/Futurism, Motion-driven).

Placement: a project-level decision, so it is asked once in `/project-scaffold` (Q8), written to `AGENTS.md` `conventions:` and built into the theme by FE-2. The designer only reads the one line; the style rules live in a reference read once per project.

### Files

| # | File | Contents | Size |
|---|---|---|---|
| U1 | `skills/project-scaffold/references/ui-style.md` (new) | **Decision table** Domain × Sector × who uses → style: government / official service → **Minimal + Flat** (formal, high contrast, no decoration, light only, motion none); business staff tool or back office (clinic, inventory, ERP, admin) → **Material** on MUI or **Flat/Minimal** on shadcn (dense, one accent, dark mode optional); customer app (loyalty, self-serve, booking) → **Flat with brand color**, roomier, brand accent in empty states, dark mode optional; dashboards or KPI screens inside any of these → **Bento grid** for that page type only; marketing or landing → out of scope here (`frontend-design`). **Not for these projects unless the brief asks**: Neumorphism (fails WCAG contrast), Glassmorphism and Liquid Glass (blur cost on low-end devices; weak contrast over content), Claymorphism and Skeuomorphism (playful; wrong register for staff and official tools), Brutalism/Neubrutalism and Maximalism (reading cost in long sessions; clashes with Lao type rules), Retro/Futurism (brand only), Motion-driven as a style (motion level stays `minimal` or `default` per `ui-design`; a brand may raise it). Each row states what FE-2 sets: palette tone (one primary, status colors), radius (4–8 px flat, 12+ customer), elevation (none/flat vs Material levels), density (`size="small"` tables for staff), dark mode (toggle built or not), motion level, and the `Personality:` default row of `ui-design`. Sources listed as links (uistyleguide.com, IxDF top UI trends, Figma web design trends). | ~4.5K chars |
| U2 | `skills/project-scaffold/SKILL.md` | §2 adds **Q8 UI style** (frontend role): `-> <row of references/ui-style.md> (from Domain/Sector/note)`, plus brand color: `-> <hex from a logo or brand guide the user names> | starter palette primary (guess)`; when `AGENTS.md` lacks `Domain:` or `Sector:`, Q8 asks them first (one line each). §3 `AGENTS.md lines` gains `UI style: <style>; personality: <row>; brand: <hex or starter>; dark mode: <yes | no>`. FE-2 `touch:` gains "theme built from the `UI style:` line (palette tone, radius, elevation, density, dark mode toggle only when `yes`)"; FE-4 Visual check compares the login screen and shell with that line. | +~600 chars |
| U3 | `skills/ui-design/SKILL.md` §1, after the "Start from the first words of the `note:`" paragraph | One sentence: "When `conventions:` in `AGENTS.md` has a `UI style:` line, its `personality:` is the row: write `Personality: <row> (source: conventions)` and skip the table; the style's visual rules are already in the project's theme." | +~230 chars (read by the designer every feature: ~60 tokens) |
| U4 | `agents-src/designer.md` template line 53 `Personality:` | Append "(source: conventions when `AGENTS.md` has `UI style:`)"; rebuild hosts. | ~0 |

Not in U: a new skill (the table is a reference of `project-scaffold`); changes to `frontend-theme-mui` / `frontend-theme-shadcn` (their palettes already yield to a project theme); applying a style to an existing project (that is a theme refactor the user plans as a feature, with `frontend-design` when brand-facing); the depth and experimental families as selectable rows (listed with the reason they are out, pickable only when the user names one in the brief).

### Verify after applying

- `bash tools/check-plugin.sh` (still 63 skills: U1 is a reference); `bash tools/build-hosts.sh` then `--check` (U4).
- Walk the table for the three real cases: dental (business, clinic staff, MUI) → Material, dense, dark mode no; a government service portal → Minimal + Flat, light only; a loyalty customer app → Flat with brand color, roomier. Each row yields a complete `UI style:` line.
- `ui-design` §1 and U3 do not contradict: the table still applies when the line is absent (existing projects).
- Not verified until dry-run 3: Q8 asked and answered, the line written, FE-2 building the theme from it, the designer citing `(source: conventions)`.

### Cost

Reference read once per project at scaffold time (~1.1K tokens). Per feature: +60 tokens in the designer's `ui-design` read, and the designer no longer re-derives the Personality (the dental run wrote the derivation with its doubt in every design). Everything else unchanged.

U5 (added 2026-11-28 before approval, "เพิ่ม U5 แล้ว Approve U"): FE-2 also writes `docs/design-system/README.md` (about 30 lines: the `UI style:` line expanded into palette tokens, radius, elevation, density, dark mode, motion level, icon set, Lao type rule), and the `AGENTS.md lines` of `/project-scaffold` add `Design: { system: docs/design-system }` when the profile has no `Design:` line. No new rule for any agent: `plan-contract` already puts `Design:` into the `Project type` block, the designer reads the README in full (step 1a) and the frontend agent reads its visual sections (step 2a). Cost about 400 tokens per UI agent run; the README is the one place to update when the theme changes.

### Applied: group U with U5 (2026-11-28, decided "เพิ่ม U5 แล้ว Approve U")

- U1 `skills/project-scaffold/references/ui-style.md` (5.0K chars): decision table of 6 rows (government → Minimal + Flat; business staff on MUI → Material; on shadcn → Flat + Minimal; customer app → Flat with brand color; dashboards → Bento for that page; marketing → out), each with the Personality row and what FE-2 sets; section 2 lists the eight styles the table never picks with the reason (contrast, blur cost, register, Lao type rule, brand-only); section 3 the `UI style:` line and the design-system README contents.
- U2 `project-scaffold/SKILL.md`: Q8 (asks `Domain:`/`Sector:` first when missing; brand hex or `starter`); `AGENTS.md lines` gained the `UI style:` line and `Design: { system: docs/design-system }` when absent; FE-2 lists `docs/design-system/README.md`, the reference and the theme `touch:`; FE-4 Visual check compares with the line and README; closing paragraph names `UI style:` and `Design:`. 12.1K → 13.7K chars.
- U3 `ui-design` §1 one sentence (+260 chars). U4 `agents-src/designer.md` template `Personality:` source; hosts rebuilt, `--check` OK.
- Checks: `check-plugin.sh` OK (63 skills), `claude plugin validate .` passes with warnings.
- Table walk: dental (business, clinic staff, MUI note "staff app") → Material, Back office/Work tool, dark mode no; a government portal → Minimal + Flat, Official service, light only; a loyalty member app → Flat with brand color, Customer app. Each gives a complete line.
- Not verified until dry-run 3: Q8 asked, the lines written, FE-2 building theme and README from them, the designer citing `(source: conventions)`, the frontend agent reading the README through `Project type`.

## Group Q: skill-standard fixes from the skill-creator audit (not yet approved; written 2026-11-28)

Audit (scratchpad `skill_audit.py`, read-only): 63 skills, all with frontmatter, name = folder, none over 500 lines, long material already in `references/`; 37 with no finding. Findings: six descriptions over 120 words (the standard says about 100; descriptions sit in every session's context, 4,737 words ≈ 6.4K tokens in total); ten references over 300 lines without a contents list; two reference files no SKILL.md points to; ten descriptions with no when-to-use cue, of which only `ux-heuristics` matters (the plan skills are called by name from `agent-workflow`, `nextjs-server-actions` says "Read BEFORE" and the regex missed it, the `dart-*` skills are vendor copies); 11 ALL-CAPS imperatives (skipped: low value, several inside quoted code). `project-scaffold` passes the standard; its six task blocks are prose where the standard prefers a copyable template.

### Files

| # | File | Change | Effect |
|---|---|---|---|
| Q1 | `description:` of `backend-standard`, `structured-logging`, `backend-auth`, `backend-postgres`, `github-flow`, `frontend-i18n` | Rewritten to 90–100 words each, every trigger phrase kept, filler removed. Drafts (final text, approved with this plan): **backend-standard** "The hub skill for Go + Fiber backends: layering (handler → service → repository), package layout, Effective Go naming, the new-module checklist, and the bootstrap procedure with starter files in assets/. Has a Fiber version router: read go.mod, then only references/v2.md or v3.md. Use it whenever you structure a Go backend, decide which layer logic belongs in, place or reuse a shared helper, scaffold a project, set up config, DB or middleware, add a module, or check layer boundaries, even when the user only says "where should this go", "clean architecture", "set up Fiber" or names a handler, service or repository. All other backend-* skills build on it." **structured-logging** "The LaoITdev logging contract: the shape of every log line in every service (Next.js/TypeScript and Go/Fiber): field names, level policy, request-id propagation, redaction, event naming, what not to log. Read before writing, editing or reviewing any code that emits a log or reports an error, even when the user says only "add a console.log", "handle this error", "why can't I find this request in the logs" or "clean up these logs", and whenever code with console.log, fmt.Println, log.Printf or ad-hoc logger.info strings is touched: untyped logging drifts from the contract unless checked here. Tracing and metrics are out of scope." **backend-auth** "Authentication for a Go + Fiber backend on backend-standard: replace the starter's Auth stub, a login endpoint (bcrypt, one 401 for every failure, a rate limit), issue and verify tokens, a profile endpoint, a role gate, and the choice between HS256 JWT, a database session token, or an external OIDC provider (Zitadel, Keycloak) via JWKS. Use it for any task that says login, sign in, token, JWT, session, password, role gate, "replace the auth stub" or "protect these routes", even when the plan names only the endpoint. Not for a contract's Who: line inside an ordinary endpoint (backend-standard's IDOR row), refresh tokens, password reset, 2FA or social login." **backend-postgres** "PostgreSQL + SQL conventions for Go backends on Squirrel and pgx through database/sql: $1 placeholders, INSERT ... RETURNING, schema design (identity or uuid keys, text, timestamptz vs date, jsonb, CHECK over ENUM), indexes (FK, partial, GIN), transactional migrations, row locks, mapping Postgres error codes. Use it whenever you write or review database code, design a table or migration, build a query, add an index, pick a column type or wire a transaction, even when the user only says "add a table", "write this query", "why is this slow" or shows a .sql file. Use it instead of backend-mysql when AGENTS.md says Database: postgres or go.mod requires github.com/jackc/pgx." **github-flow** "Decide and publish version numbers and drive the branch-to-release cycle: turn an issue into a traceable branch, judge whether a change is breaking, compute the semver bump from commit history, write a PR an approver can decide from. Use it whenever the user mentions an issue number, asks what branch to create, asks to stage, commit or merge, wants a review before committing, asks whether a change is major, minor or patch, asks the current or next version or where it lives in Go, React or Next.js, or prepares a PR or release ("start issue 42", "ready to PR", "cut a release", semver, changelogs, git tags)." **frontend-i18n** "Translation and i18n rules for this project's frontends: react-i18next on React + Vite, next-intl on Next.js App Router. Use it whenever writing any user-visible string, a form with validation messages, API or business error text, adding or renaming translation keys, or a sentence that holds a link, bold text or a number. Also when the user says "translate this", "don't hardcode this string", "why is my key showing instead of the text", or mentions Trans, t.rich, useTranslations, getTranslations, locale switching or plurals. Read it before typing an English string into a component: retrofitting translations means touching every file again." | −~240 words ≈ −300 tokens every session |
| Q2 | `ux-heuristics` description | Append: "Use it whenever a task writes or reviews a screen, form or flow for Lao, government or business users, even when the user says only "check the UX" or "is this screen OK"." Other cue-less descriptions left as they are (reason above). | +25 words |
| Q3 | Contents list after the first paragraph of 10 references: `backend-auth/references/jwt-hs256.md`, `oidc-jwks.md`, `session-db.md`; `frontend-theme-mui/references/form-composition.md`; `frontend-theme-shadcn/references/form-composition.md`; `react-standard/references/render-performance.md`, `core-infrastructure.md`; `nextjs-standard/references/render-performance.md`; `backend-file-upload/references/examples.md`; `github-flow/references/version-plumbing.md` | A `Contents` block: one line per `## ` heading in file order, heading name plus at most six words on what it holds, no line numbers (they drift). Headings are not changed. | +~350 chars per file, read only when the reference is read |
| Q4 | `react-tanstack-router/SKILL.md` references list (line 20 area); `prototype/SKILL.md` | Add `- references/authenticated-routes.md — <one line from its first heading>` (read the file when applying). Add one line to `prototype`: "`agents/openai.yaml` is the Codex agent manifest for this skill; nothing to read." | ~0 |
| Q5 (recommended) | `project-scaffold/SKILL.md` §3 and new `references/tasks.md` | Move the six task paragraphs (BE-1, BE-2, FE-1 to FE-4) into `references/tasks.md` written as real `- task:` blocks with the `plan-be`/`plan-fe` fields (copyable, not prose); §3 keeps the header rules, the `AGENTS.md lines`, the order line and "read `references/tasks.md` and copy the blocks of the empty roles". SKILL.md 13.4K → ~6.5K chars. | token-neutral (read once per project, one more file open); clearer, fewer plan-writer errors |

Not in Q: the ALL-CAPS words; descriptions of `plan-*`, `project-profile`, `agent-workflow` (called by name); the `dart-*`/`flutter-*` vendor skills; running the skill-creator eval loop or description optimizer (dry-run 3 is the real test; the optimizer costs dozens of `claude -p` runs for a triggering gain the by-name routing does not need).

### Verify after applying

- `python3 -I <scratchpad>/skill_audit.py .`: the only remaining findings are the known false positives (`agent-workflow` host tools, `plan-contract/delta.md`, cue regex on `plan-*`, `dart-*`, `nextjs-server-actions`) and no description over 100 words.
- `bash tools/check-plugin.sh` (63 skills); `claude plugin validate .`.
- Q3: every `Contents` line matches a `## ` heading of its file (a script compares them).
- Q5: `grep -c '^- task:' skills/project-scaffold/references/tasks.md` = 6; SKILL.md still names every field, `Caps: scaffold` and the `AGENTS.md lines`.
- No `agents-src` change, so no host rebuild.

### Cost

Q1 saves about 300 tokens per session for every user of the plugin; Q2 and Q3 add text only where it is read; Q4 and Q5 are neutral.

### Applied: group Q (2026-11-28, decided "Approve Q")

- Q1: six descriptions rewritten as folded YAML (`>-`) with the approved drafts; word counts 99–108 (plan said 90–100: the drafts were kept as approved; the Python count treats "+" and "→" as words). Description total 4,737 → 4,577 words (≈ −215 tokens per session). Q2: `ux-heuristics` gained its when-to-use sentence (73 words).
- Q3: `**Contents**` block (one line per `## ` heading, in file order, heading plus a few words) inserted before the first heading of the ten references; a script asserts every line matches a heading (10/10). Descriptor words checked against each file's text (`WeakMap`, `ResizeObserver`, `aria-invalid`, `ldflags`, `react-number-format`, ...); three descriptors reworded where the first guess did not appear in the file (`Profiler`, `FieldError`, Next.js "header").
- Q4: `react-tanstack-router` references list names `authenticated-routes.md` (beforeLoad + redirect, pathless `_layout` guard); `prototype` says what `agents/openai.yaml` is.
- Q5: `project-scaffold/references/tasks.md` (10.6K chars, six `- task:` blocks in `plan-be`/`plan-fe` field order, every `<...>` a fill-in); SKILL.md §3 now points to it, 13.4K → 7.3K chars, 56 lines.
- Checks: `skill_audit.py` leaves only the known false positives (`agent-workflow` host tools, `plan-contract/delta.md`, cue regex on `plan-*`/`project-profile`/`nextjs-server-actions`/`dart-*`) and the skipped ALL-CAPS items; no description over 108 words; `check-plugin.sh` OK (63 skills); `claude plugin validate .` passes with warnings; no `agents-src` change.
- Not verified: whether the shorter descriptions still trigger as often (no description-optimizer run); the task blocks of `tasks.md` against `review-standards plan` on a real plan (dry-run 3).

## Group H: inject `agent-workflow` only in profiled workspaces (not yet approved; written 2026-11-28)

Why. The plugin is now installed at user scope, so `hooks/session-start.sh` runs at the start (and after every `/clear` and compact) of every session in every folder, and injects the whole `agent-workflow` skill: 9.5K chars ≈ 2.4K tokens, cache-written on the first turn and re-read on every turn after. The workflow itself cannot run without an `AGENTS.md` that has `repos:` (its rule 1 stops and asks for `/project-profile`), so in every other folder the injected text is never used. Of the 62 folders under `~/workspace`, 8 have such an `AGENTS.md`; the other 54 (this plugin repo, bots, scripts, old projects) pay for nothing. A 10-turn session there pays about 2.4K × (1.25 + 0.9) ≈ 5K weighted units; across the user's sessions this is the largest avoidable cost the plugin has left. Skill descriptions (≈ 6.1K tokens) stay: that is what lets a session in a new folder find `project-profile` and `project-scaffold` at all.

What stays reachable. A folder without a profile still gets a one-line notice, so a feature request there leads to `/laoitdev-workflow:project-profile`, and the next session (or `/reload-plugins`) gets the full rule. The `agent-workflow` skill is also loadable by name at any time (its description already says so), which is what the user's `~/.claude/CLAUDE.md` rule relies on.

### Files

| # | File | Change |
|---|---|---|
| H1 | `hooks/session-start.sh` | After `root=` and before reading the skill: `ws="${CLAUDE_PROJECT_DIR:-$PWD}"` and `if ! grep -qs '^repos:' "$ws/AGENTS.md" "$ws/CLAUDE.md"; then` print the short notice and exit: `Plugin root: <root>. laoitdev-workflow is installed but this folder has no AGENTS.md with repos:, so the workflow rule was not loaded. For feature work here run /laoitdev-workflow:project-profile first (then /laoitdev-workflow:project-scaffold for an empty repo); the full rule is the skill laoitdev-workflow:agent-workflow.` (same JSON escaping and the same per-host output shape as today; about 330 chars ≈ 85 tokens). Everything else unchanged. `CLAUDE_PROJECT_DIR` is what Claude Code sets for hooks; `$PWD` covers Cursor and Codex, which start hooks in the workspace. |
| H2 | `skills/agent-workflow/SKILL.md` description | "Injected at session start" → "Injected at session start in a workspace whose AGENTS.md has repos:" (+9 words) |
| H3 | `README.md` lines 21 and 41; `docs/hosts.md` line 24 area | Say the hook injects the rule only in a profiled workspace and prints a one-line notice elsewhere; line 41's warning about `--scope user` becomes "a user install costs one line per session outside profiled workspaces". |

Not in H: changing the matcher (`compact` must re-inject, since the summary drops the rule); a per-project opt-out flag (the `repos:` test is the opt-in); touching `hooks-cursor.json` or `codex-hooks.json` (same script).

### Verify after applying

- Run the script three ways and parse each output with `python3 -c 'import json,sys; json.loads(sys.stdin.read())'`: `CLAUDE_PROJECT_DIR=~/workspace/dental-clinic-test` → full rule (contains `## 1. Classify`, length as today); `CLAUDE_PROJECT_DIR=<this repo>` (AGENTS.md without `repos:`) → the notice only; an empty temp folder → the notice only; `CURSOR_VERSION=1` once → `additional_context` shape.
- `bash tools/check-plugin.sh`; `claude plugin validate .`; a new session in this repo shows the notice line and no `## 1. Classify` text in its context (the user confirms once).

### Cost

Sessions in profiled workspaces: unchanged. Every other session: −2.4K tokens of injected text (≈ −5K weighted units per 10-turn session), +85 tokens of notice.

### Applied: group H (2026-11-28, decided "Approve H")

- H1 `hooks/session-start.sh`: `ws="${CLAUDE_PROJECT_DIR:-$PWD}"`; the full rule is built only when `grep -qs '^repos:' "$ws/AGENTS.md" "$ws/CLAUDE.md"` succeeds; otherwise `ctx` is the one-line notice (371 chars of JSON). Escaping and per-host output shape unchanged.
- H2 `agent-workflow` description: "Injected at session start in a workspace whose AGENTS.md has repos:; load it by name elsewhere, and again after a context summary drops it." H3 README lines 21 and 41 and `docs/hosts.md` line 24 describe the condition (Cursor/Codex cwd assumption marked unverified).
- Tests (direct pipe into `json.loads`; an earlier failure was the zsh `echo` of the test harness expanding `\n`, not the script): dental → full rule 9,499 chars, placeholders resolved; this repo (AGENTS.md without `repos:`) → notice; empty folder → notice; no env with cwd = dental → full rule; `CURSOR_VERSION=1` → `additional_context` shape for both cases. `check-plugin.sh` OK (63 skills), `claude plugin validate .` passes with warnings, `bash -n` OK. Cache copy of the script synced.
- Not verified: a real new session in this repo showing only the notice (the user sees it at the next session start); Cursor and Codex hook cwd.

## Refactor closed (2026-11-28, "clear ทุกอย่างได้เลยเพื่อปิดการ refactor plugin")

Applied today, in order: S (security rows), A (`backend-auth`), P (`project-scaffold` stage + `tools/scaffold-be.sh`), U + U5 (UI style at scaffold, design-system README), Q (skill-standard fixes from the skill-creator audit), H (hook injects the rule only in profiled workspaces). Plugin state: 63 skills, 5 agents, installed at user scope and read from this folder; `~/.claude/commands` and `~/.claude/agents` copies and the four `.claude/settings.local.json` files are gone, so the plugin is the single source. Clean-up done on the user's choice: `dryrun-logging` and `dryrun-supplies` deleted, today's three backup folders deleted, the session scratchpad emptied. Kept: `dental-clinic-test` (the dry-run record), the plan logs at the repo root, and `~/.claude/plugins/cache/laoitdev` (the user-scope registration in `installed_plugins.json` points at it, so it stays as a synced mirror; the three stale local entries in that registry are harmless). Open for later: dry-run 3 (`/project-profile` → `/project-scaffold` → one feature with login) is the first real test of P, U, H and the new task blocks.

### Applied: version 0.2.0, author, license (2026-11-28, "0.2.0, LaoITdev, MIT")

- `.claude-plugin/plugin.json`: version 0.2.0, `author: {name: LaoITdev}`, `license: MIT`; `.codex-plugin/plugin.json` and `.cursor-plugin/plugin.json`: version 0.2.0. New `LICENSE` (MIT, Copyright (c) 2026 LaoITdev); README gained a License section (`skills/frontend-design` keeps its own `LICENSE.txt`).
- `claude plugin validate .`: passes with no warnings (the author warning is gone; the only remaining note is the optional directory-listing icon). `check-plugin.sh` OK (63 skills).
- `claude plugin update laoitdev-workflow@laoitdev` (local scope of this folder) and `--scope user`: registry now 0.2.0 for both; Claude Code created `~/.claude/plugins/cache/laoitdev/laoitdev-workflow/0.2.0` itself (63 skills, identical to the folder, hook identical). The 0.1.0 cache and the three stale local registry entries (dental, two deleted dry-runs) remain and are harmless. Restart or `/reload-plugins` applies the version.
