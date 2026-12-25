---
name: github-flow
description: >-
  Decide and publish version numbers and drive the branch-to-release cycle: turn an issue into a traceable branch, judge whether a change is breaking, compute the semver bump from commit history, write a PR an approver can decide from. Use it whenever the user mentions an issue number, asks what branch to create, asks to stage, commit or merge, wants a review before committing, asks whether a change is major, minor or patch, asks the current or next version or where it lives in Go, React or Next.js, or prepares a PR or release ("start issue 42", "ready to PR", "cut a release", semver, changelogs, git tags).
---

# GitHub Flow + Versioning

Take work from issue to released version without anyone guessing a number.

## Scope

This skill owns **the version contract**: what the number is, how it is
computed, what makes a change breaking, and what an approver needs to say yes.

It does not own general git craft — atomic commits, change sizing, worktrees,
bisect, pre-commit secret scanning. Defer to `git-workflow-and-versioning`
(addyosmani/agent-skills) if installed; do not restate its guidance here.

Where they differ, this skill wins on three points only: branch names include
the issue number; commit prefixes carry scopes and the `!` breaking marker
(the calculator depends on both); and squash policy follows the rules below.

Works on GitHub and GitLab — the platform is determined once in Preflight, not
assumed. On GitLab, MR replaces PR and `glab` replaces `gh` throughout; read
`references/gitlab.md` for the differences. One difference is not cosmetic:
**on GitLab Free, approvals do not block a merge**. Say so plainly rather than
implying the gate is as strong as GitHub's.

## Never done without being asked

| Action | Rule |
| --- | --- |
| `git add` | Only the exact files named and confirmed. Never `-A` or `.`. |
| `git commit` | Propose the message, wait for a yes, commit in a later turn. |
| `git tag` / `git push` | Show the version and its commits, wait for confirmation. |
| merge into `develop` | Only via `/github-flow merge`, after confirmation. |
| merge into `main`, approve | Never. `main` goes through `/github-flow release`. |

"Fix the quota bug and commit it" said at the start of a long task authorises
the fix, not the commit — nobody has seen the code yet. Ask again once it
exists.

**In Cursor, committing bypasses the review UI.** Cursor writes edits to disk
and then shows Keep/Undo. `git status` and `git diff` look identical before and
after Keep, so **there is no way to detect whether the user has reviewed
anything**. Committing is equivalent to pressing Keep on every file and it
destroys Undo. Asking is not a formality a careful agent could skip by checking
something; it is the only channel that exists.

So after writing code: **stop, end the turn.** Do not stage, commit, or offer
to. When the user comes back and asks to commit, that request is the signal. If
it is unclear they have been through the diff, ask once — then trust the
answer.

## The one rule that shapes everything

**You do not choose the version number. The commit history does.**

If the same history could produce different numbers on different days, the
number promises nothing. The bump is computed by `scripts/next-version.sh` from
commit prefixes — never by reading a diff and forming an opinion about how big
it feels.

What you *do* judge is narrower and more useful: **is this change breaking?**
That needs real understanding of who calls this code, and it is the one place
your judgment earns its keep. Once answered, the prefix follows mechanically.

Never run `npm version`, `git tag`, or hand-edit a version field to a number
you picked.

## Branching

`main` is always deployable; everything else is a short-lived branch off it
returning via an approved PR. No `release/*`, no `hotfix/*` — a hotfix is a
`fix/` branch that moves faster.

**`<type>/<issue-number>-<short-slug>`** — `feat/42-asset-transfer-approval`,
`fix/47-quota-off-by-one`, `refactor/51-split-asset-service`,
`chore/55-bump-fiber`, `docs/58-api-auth-guide`.

Slug: lowercase, hyphens, 3–5 words, naming the outcome not the mechanism.
Always include the issue number. If there is no issue, create one first.

**If the repo has a `develop` branch**, it is an environment branch mapped to a
test deployment, not Git Flow. Feature branches go to `develop`; `develop`
reaches `main` via a release. See `references/environment-branches.md`.

**Squash policy** — the direction that matters:

| Merge | Strategy |
| --- | --- |
| `feat/42-…` → `develop` or `main` | squash is fine — one issue, one commit |
| `develop` → `main` | `--no-ff`, **never squash** |

Squashing a release collapses many `feat` and `fix` commits into one; the
calculator then sees a single change and the version comes out wrong.

## Commit format the calculator depends on

```
<type>(<scope>)<!>: <subject>

<body: why, not what>

BREAKING CHANGE: <what a consumer must do>
Refs #<issue>
```

| Element | Effect |
| --- | --- |
| `feat:` | MINOR |
| `fix:` / `perf:` | PATCH |
| `!` after scope, or a `BREAKING CHANGE:` footer | MAJOR |

`refactor` `chore` `docs` `test` `build` `ci` `style` `revert` produce no bump.
`refactor:` giving no bump is deliberate — if behaviour changed observably it
was not a refactor.

**Scope** is the area touched: `api`, `web`, `db`, `auth`, `deploy`, or a
domain like `asset`, `quota`. One per commit. A malformed subject is invisible
to the calculator: a `fix` typed as "fixed the thing" produces no patch bump and
nobody notices until a release is missing a fix.

`!` applies to any type — `fix(auth)!:` is MAJOR, because a fix that stops
something working is still breaking.

Examples: `feat(asset): add cross-district transfer endpoint` ·
`fix(quota): exclude decommissioned vehicles from count` ·
`feat(api)!: rename org_id to unit_id in responses`

## Commands

### Preflight — before any command

```bash
test -x scripts/next-version.sh
```

Missing means the repo is not wired. Do not fail and do not improvise a
version — offer to fix it and wait for a yes (the seed tag push and the
protection change both touch the remote). Locate the installed skill by
probing, since the path varies by install method:

```bash
for d in <plugin-root>/skills/github-flow ~/.claude/skills/github-flow .claude/skills/github-flow \
         .agents/skills/github-flow ~/.agents/skills/github-flow; do
  [ -x "$d/scripts/init-repo.sh" ] && echo "$d" && break
done
```

**Determine the platform from the remote — never guess, never default, never
infer from what happens to be in context.** Any command that shells out for an
issue, PR/MR, or repo API call needs this first:

```bash
git remote get-url origin
```

`gitlab` in the URL → GitLab, use `glab`. `github` in the URL → GitHub, use
`gh`. No remote or an ambiguous self-hosted host → ask once rather than
picking one; do not let a reference file's filename (e.g. having read
`gitlab.md` earlier in the session) substitute for checking the actual repo.
Establish this once per session and reuse it — do not re-derive it from prose
elsewhere in this file.

### `/github-flow init`

Run `<skill-dir>/scripts/init-repo.sh`. It copies the calculator, CI, PR
template and lint; seeds the first tag; applies branch protection. Detects
platform from the remote (`--github` / `--gitlab`), solo vs team from commit
authors (`--solo` / `--team`), and a `develop` branch (which prevents forcing
squash). `--no-ci` for manual deploys, `--dry-run` to preview, `--update` to
refresh files only. Re-running is safe.

Afterwards tell the user plainly that `references/breaking-changes.md` was
written from a generic stack and needs a pass by someone who knows this repo's
real consumers.

### `/github-flow start <issue>`

Base branch: **`develop` by default** (or `main` if the repo has no `develop`).
**Switch to `main` instead when the user says "hotfix," "production is down,"
"prod is broken," or anything describing a live incident** — do not wait for
them to also spell out "branch from main." A hotfix branching from `develop`
would carry unreleased work into production; recognizing the situation from
words like `hotfix` / `production down`, not just an explicit branch name, is
what actually prevents that.

State which base you used and why, so a wrong guess is caught immediately:
"branching from `main` — this sounds like a live incident" or "branching from
`develop`, the default."

Read the issue, confirm the chosen base is current, classify the type, create
the branch, report it. If the issue mixes a fix and a feature, propose
splitting — one branch, one type. If the tree is dirty, stop and show what is
uncommitted rather than stashing.

An issue label (`bug`, `feature`) is a useful hint for the type, but the
prefix is what sets the version — if the label says `bug` and the work is
actually a new capability, say so and use `feat:`. Testers label from their
point of view, not the calculator's.

Accepts a plan or spec file instead of an issue number. Then: assess breaking
impact, how many branches it should be, whether it needs a migration or env
var, and whether it touches another repo — **before** creating anything.

### `/github-flow stage`

Stage a reviewed set of files. Useful when splitting a branch's changes into
several commits.

1. List the files you would stage, grouped by intent, with a one-line reason
   for the grouping. Name every path — **never `git add -A`, `git add .`, or a
   bare directory**, which sweep in things nobody looked at.
2. Wait for a yes, then run `git add` with exactly that list.
3. Say what remains unstaged, so the next commit is obvious.

Do not print a command for the user to paste. Once they have reviewed and said
yes, retyping it themselves adds nothing.

### `/github-flow commit`

**A separate turn from writing code. Always.** Never commit in the turn that
produced the code, and never stage in that turn either.

If nothing is staged, do not stop at a file list. Propose the files **and** the
message together and ask once — a single yes then covers both, and the user
confirms the same decision they would have confirmed twice:

> These 11 files are the approval screen. Stage them and commit as
> `feat(web): add transfer approval screen`?

The gate is that a human said yes to a specific set of files with a specific
message. It is not that they typed `git add` with their own hands. If the user
has said they will stage themselves, respect that for the rest of the session
and go back to listing only.

Once staged:

1. Read `git diff --staged`, summarise what changed. Write the message from the
   diff, not from what the issue asked for — issues drift, diffs do not.
2. Flag anything unintended: a stray file, debug output, a commented block, a
   secret-shaped string, unrelated formatting churn.
3. Show the message and **wait for a yes** before running `git commit`.

On a repo with no reviewer and no CI, this is the only review the change ever
gets.

### `/github-flow merge`

Land a feature branch on `develop`. **Refuse if the target is `main`**, with
one exception: a hotfix branched from `main` (see `start`) merges to `main`
first, skipping `rc` — production is already broken, and a QA round is not the
priority. `/github-flow release` still runs immediately after, to tag and
deploy.

**A hotfix is not done at that point.** The same fix must also reach
`develop`, or it disappears the next time `develop` is released — the classic
way a fixed bug comes back. Do this right after production is stable, as a
second, ordinary `/github-flow merge` targeting `develop`. Say this out loud
as a remaining step rather than letting the user assume the incident is
closed.

1. Confirm the tree is clean and the current branch is a feature branch.
2. **Decide squash from the branch's commit subjects**, do not ask:
   - one commit → no squash, nothing to gain
   - every subject parses as a conventional commit and names a real step →
     no squash, keep them; they are useful to `git bisect` later
   - any subject fails to parse, or is noise like `wip`, `fixup`, `typo`,
     `address review comment` → squash into one conventional commit, composed
     from the combined diff
3. State the decision and the resulting message, then **wait for a yes**.
4. `git switch develop && git pull`, merge, push, delete the merged branch.

`--no-ff` when keeping commits, so the branch's shape stays visible in history.
`git merge --squash` plus a single commit when squashing.

Finish by reporting drift, which is what tells the user whether it is time to
hand a build over:

```bash
git describe --tags --match 'v*-rc.*' --abbrev=0   # last rc
git log --oneline <last-rc>..develop               # since then
```

Say it plainly — "develop is now 3 commits ahead of v1.3.0-rc.1" — and stop.

**Whoever opened the issue closes it.** An issue the user wrote themselves can
be closed on merge — offer it. An issue a tester opened must stay open until
they have retested and closed it: closing it announces on their behalf that
the problem is gone, before they have looked. Set a `needs-retest` label
instead, so they know it is their turn.

**Do not tag.** An rc is a handoff to people; deciding a build is ready for
testers is a separate decision from merging code. Tagging every merge produces
rc.1, rc.2, rc.3 from three features and leaves the test team unsure which
build they were asked to look at.

### `/github-flow review [pr-number]`

**No argument** — report on the working tree or staged changes without staging
or committing: what changed grouped by intent; anything accidental; anything
the breaking-change checklist touches; what is missing (a test, an error path,
a migration). Be specific about concerns and brief about what is fine — a
review that praises everything is not a review.

**With a PR/MR number** — a senior reviewing a junior's submission locally,
before it lands on `develop` and before any `rc`. Fetch it, check it out, and
apply the same reporting above against `develop`, not against `main...HEAD`.

Before switching, check for the reviewer's own uncommitted work and stop if
any exists — do not stash it silently to make room. Use the CLI established in
Preflight to check out the submission correctly for whichever platform this
repo is on (`gh pr checkout 47` or `glab mr checkout 47`), and note which
branch you came from so returning afterward is one command:

```bash
gh pr checkout 47      # GitHub
glab mr checkout 47    # GitLab
   ...review...
git switch <branch the reviewer was on>
```

State a verdict at the end — approve, request changes, or block on a specific
concern — not just a list of observations. This command never commits, pushes,
or edits on someone else's branch; the author fixes their own code.

**Small** (typo, naming, a stray debug line) — a PR/MR comment is enough:

```bash
gh pr comment 47 --body "..."      # GitHub
glab mr note 47 --message "..."    # GitLab
```

**Large** (unintended breaking change, logic wrong enough to need redesign) —
open an issue capturing what was found and why it matters, link it to the
PR/MR, and leave the PR/MR open rather than closing it yourself:

```bash
gh issue create --title "..." --body "..." --assignee <pr-author>
gh pr comment 47 --body "Blocked on #NN"
```

Default the assignee to whoever authored the PR/MR — they are the one who
fixes it — unless the user names someone else.

Either way, return to the reviewer's own branch before doing anything else —
it is easy to keep working on someone else's checkout by mistake. Once
approved, the normal path continues: the author's branch is landed with
`/github-flow merge`, then an `rc` when the round is ready for the test team —
this review is a step *before* either, not a replacement for them.

### `/github-flow pr`

**Write it for the approver, not the author.** They did not write this code and
have none of your context.

1. Walk `references/breaking-changes.md` against `git diff main...HEAD`.
2. If anything trips, the commit needs `!` and a `BREAKING CHANGE:` footer.
   Amend it.
3. Run `scripts/next-version.sh` for the resulting version.
4. Add the `CHANGELOG.md` entry now, while the impact is fresh — Added /
   Changed / Fixed / Deprecated / Removed / Security, phrased around user
   impact. Reconstructing it later from commit archaeology loses half.
   **Leave out fixes for bugs that never reached users** — a defect found and
   fixed within the same release cycle is invisible from outside, and listing
   it makes the changelog read as though something broke when nothing did.
5. Open the PR from `assets/pr-template.md`, stating current → next version.
   Check off migration/env/deploy boxes automatically when the diff doesn't
   touch those areas — a frontend-only PR should never make the reader wonder
   about a database migration that plainly isn't there.

Three things the approver cannot get anywhere else: **what breaks and for
whom** (a named consumer, not a reflexive "nothing"), **what deploying
requires** (migration, env var, restart), **how to verify** (what to click and
what should come back — not "run the tests").

Never mark a section satisfied without checking it. One box ticked unchecked
and the approver stops trusting all of them. Do not merge.

### `/github-flow status`

`scripts/next-version.sh --verbose` — latest tag, commits since, their types,
the version if released now. Name any unparseable commit.

With a `develop` branch, check drift both ways:

```bash
git log --oneline origin/main..origin/develop   # waiting to be released
git log --oneline origin/develop..origin/main   # must be empty
```

A non-empty second list means something reached production without passing
through test — usually an urgent fix on `main`. Say so prominently and
recommend merging `main` back into `develop` first. This is what makes fixed
bugs reappear.

### `/github-flow rc`

Hand a build to testers. Only on `develop`.
`scripts/next-version.sh --pre rc --verbose`, show the commits in this round,
tag after confirmation.

Tell the user the testers should **report against the tag, not "develop"** — a
sign-off naming a branch names a moving target. List the issues this round
closes or claims to fix (`git log <last-rc>..develop`), so testers know what to
look at rather than guessing which of their reports was addressed. If `develop` moved since the
last rc, those commits go into the next round; do not re-tag the same number.

### `/github-flow release`

Default branch, clean tree, CI green where it exists.

**With a `develop` branch, merge the approved tag, not the branch:**

```bash
git switch main
git merge --no-ff v1.3.0-rc.2 -m "chore(release): rc.2, approved by test"
```

Merging `develop` ships whatever it contains now, which may exceed what was
approved. If the user asks for it anyway, check whether `develop` moved past
the rc and say so before doing it.

1. `scripts/next-version.sh --verbose`. Name any unparseable commit.
2. Show the version and the commits feeding it.
3. **Wait for explicit confirmation** — a tag is not reversible once pulled.
4. Tag and push.

**With manual deploys this command is the gate, not the PR** (see
`references/manual-deploy.md`): walk the checklist across everything since the
last tag, name what the deploy requires, and name the rollback target — saying
out loud whether the migration reverses, before tagging rather than after.

Then: deploy the tag, not the branch. A branch deploy cannot be reproduced or
rolled back to, only rolled forward and hoped over.

## What the version means

Consumers here are a React SPA calling a Go API, an office running the system,
another service importing a shared module. MAJOR = something that worked will
now fail without action. MINOR = new capability, nothing broken. PATCH =
behaviour corrected toward what was already promised.

Pre-1.0 keeps the same discipline at `0.x`: a feature bumps minor, a fix bumps
patch. Only a breaking change differs: it bumps minor too, until someone
deliberately cuts `1.0.0`. So at `0.x` a minor bump can be either; the release
notes say which.

## One version per deployable unit

Version what you deploy, not the layer you edit.

- Separate repo → one version, tagged on the default branch.
- Backend and frontend in one repo shipping together → still **one** version;
  scopes group the changelog. Split versions only create a compatibility matrix
  nobody maintains.
- Split only when a component deploys independently *and* serves different
  consumers — a shared module others import. Tag with a prefix (`api/v1.4.0`)
  and pass `--prefix`.

See `references/repo-layouts.md` for building both artifacts from one tag, and
for tracking compatibility across two repos.

## It's working if

- Every branch name contains an issue number.
- Nobody has typed a version number by hand this quarter.
- `/github-flow status` gives the same answer to any two people.
- Breaking changes were flagged at PR time, not at deploy time.
- The approver can decide from the PR body alone.
- The changelog is readable by someone who did not write the code.

## Files

- `references/breaking-changes.md` — the checklist. Read during `pr` and
  `release`.
- `references/environment-branches.md` — `develop`, rc tags, drift, squash
  rules.
- `references/repo-layouts.md` — backend + frontend in one repo vs two.
- `references/version-plumbing.md` — where the number lives per stack (Go,
  Vite, TanStack Start, Next.js, Docker) and how it reaches runtime.
- `references/manual-deploy.md` — no CI, no approver: what to drop, what
  matters more.
- `references/gitlab.md` — GitLab equivalents and limitations.
- `references/setup.md` — installing, branch protection, team size, migrating
  an unversioned repo.
- `scripts/next-version.sh` — the calculator. Deterministic.
- `scripts/init-repo.sh` — the installer.
- `assets/release.yml`, `assets/gitlab-ci.yml`, `assets/pr-template.md`
