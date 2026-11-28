<!-- .github/pull_request_template.md -->

<!-- Merging this deploys to production. Someone who did not write this code
     approves it, using only what is written below. Fill it in for them. -->

Closes #

## What and why

<!-- What changes, and the reason. One paragraph. The diff shows the how.
     Assume the reader has not seen the issue. -->

## Version impact

- Current: `vX.Y.Z`
- After merge: `vX.Y.Z`
- Bump: **patch / minor / major** — because …

<!-- Fill this from `scripts/next-version.sh --verbose`. Do not type a
     number you worked out yourself. -->

## Breaking-change check

<!-- Every PR answers this, including "no". Delete the branch that does
     not apply. -->

**No breaking changes.** Ran the checklist in
`references/breaking-changes.md`; nothing tripped.

<!-- OR -->

**Breaking.** Consumer that breaks: …
Call that fails: …
What the consumer must do: …

<!-- If breaking, the commit carries `!` and a `BREAKING CHANGE:` footer.
     Confirm that here. -->

## How to verify

<!-- Steps a reviewer can follow to see it work. Not "run the tests" —
     what to click, what to call, what to expect back. -->

## Migrations / config

<!-- Answer from what this PR's diff actually touches, not as a blanket
     question. A frontend-only PR has none of these — check the boxes and
     move on, don't leave them as something the reader has to wonder about.
     A PR touching backend, database, or deploy config must look at each
     one honestly. -->

- [ ] No database migration
- [ ] No new or changed environment variable
- [ ] No deployment change

<!-- Uncheck and explain any that do apply. This section is where the
     "code was fine, the deploy died" failures get caught. -->
