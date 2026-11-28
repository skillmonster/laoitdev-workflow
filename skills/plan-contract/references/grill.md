# Grill: business rules before the plan

Read this only when step 3c of `plan-contract`, step 5a of `plan-be`, step 8a of `plan-fe` or step 4b of `plan-mobile` says the feature fires the Grill. The method is adapted from the `grilling` skill in mattpocock/skills (MIT).

## When it fires

Any of these is true for the feature:
- money
- permission or security
- a state change with rules (which moves are allowed, who moves, what follows)
- a flow where a middle step can fail and leave partial data, or where different actors or systems take part (a hint: 3 or more steps)
- a calculation
- a limit or quota

Test: if a rule, step or branch were guessed wrong, would the business result differ (money, who may act, final status, data left behind)? Yes means it fires. A status that is only a label, a field shown or hidden, and a validation error alone do not fire it. If it does not fire, write `Grill: skipped` in the brief and stop reading.

**Light Grill.** A plain CRUD feature (no money, no calculation, no quota, no multi-step flow, no role beyond "who may call", and only a unique field, an active flag or validation rules) fires the Grill in its light form: one round, at most 3 questions, chosen from these and nothing else: (1) for each unique text field, which spellings count as the same value (case, accents, spaces, Lao tone marks; the collation decides it, see `backend-mysql`) and whether inactive rows count; (2) for an active flag, what a deactivated row may still do (listed by default, read, edited, referenced by new records); (3) who may call, only when `AGENTS.md` or the brief names more than one role. A `plan-fe` may add up to 3 screen questions of its step 8a (where an action lives, a confirm dialog, the default list filter) when neither the design nor the brief answers them; still one round. Everything else a plain CRUD needs (trim, lengths, 422 for a bad value, 409 for a duplicate, PUT replaces every field, an id must be a canonical positive integer, a cleared field is `null`) is a default the standards skills already state: write each as `Rule: <rule> (default from <skill>)` under `Constraints` without asking, and the user changes any of them when they approve the plan. The dry-run that led to this rule asked 6 questions for one unique field; 4 of them were such defaults.

## Method

1. **Look first.** Use the lookup the plan skill already does (in `plan-contract`, the nearest endpoint of the same kind for `read-also:`; in `plan-be`, `plan-fe` and `plan-mobile`, the scoping step) plus at most 3 more `rg` calls. Never ask what the code, `AGENTS.md` or the brief already answer.
2. **List the unknowns as a tree.** Some decisions wait on others (the allowed moves of a state wait on the list of states).
3. **Ask one round.** Put every question whose prerequisites are settled in one message, numbered Q1, Q2, and so on. Give each a recommended answer, worded so that "ok" accepts it:
   - `-> <answer> (from code: <path>)` when the repo shows it
   - `-> <answer> (guess)` when nothing shows it. A guess about money, permission or a state change needs an answer to each such question: "ok Q2, Q4" (naming the numbers) or the user's own words count; a bare "ok" or "follow the recommendations" does not. A later short reply to a numbered list counts only for the numbers it names. When the orchestrator offers reply buttons, each names the numbers it accepts (`ok Q1–Q4`), never "all recommendations"; the dry-run button "ตามแนะนำทุกข้อ" forced a second round for one state-change item.
4. **Wait, record, repeat.** Take the answers, recompute which questions are now open, ask the next round. At most 3 rounds and 8 questions in total.
5. **Stop** when no open question is left, the user says stop, or the cap is reached. Whatever is left goes under `Open questions` in the brief. Never write a guess down as a rule.

## What to ask (only what applies)

- **Rules and conditions:** when the action is allowed, limits, exceptions, defaults.
- **States:** the list of states, allowed moves, who makes each move, side effects (locks editing, notifies someone), final states.
- **Calculations:** formula, rounding, currency or unit, when it is computed.
- **Who:** which role may do each action. When the feature includes login, also the three questions of `backend-auth` section 2: is an identity provider in use already; must logout or a revoked account stop working at once; must a user stay signed in without logging in again, and for how long.
- **Failure:** what happens when a step fails (stop, retry, undo, keep partial), and what happens on a double submit.
- **Flow:** order of steps, who or which system does each, what starts the next step, what the user sees while waiting.
- **Edge scenarios:** for each rule about money, permission or state, state one tricky case (at the limit, two actors at once, a step fails midway) and ask whether the outcome is right. For each state change also ask what can still happen to the thing once the other actions (a bill, a payment, a cancel) have happened, so that no state is a dead end. For each approve, decline or confirm action, ask whether the request carries what the decider reviewed (the percent, the amount, a version), so that the decider cannot approve a value that changed.
- API-shape items (a) to (e) of `plan-contract` step 3c, when the plan skill says to ask them.

Never ask about visual design, colors or wording, or anything the code answers.

## Write it down

In `00-brief.md`, in short English lines (the agents read this file):
- each rule as `Rule: <the rule, its condition, who, what happens on violation>` under `Constraints`
- scope changes under `Scope`
- skipped or unclear items under `Open questions`, marked `(skipped)`
- last line of `Constraints`: `Grill: fired; rounds: R; questions: N; new rules: M` (M counts rules the user's request did not already state; a light Grill writes `Grill: fired (light); ...` and its `(default from <skill>)` rules do not count in N)
