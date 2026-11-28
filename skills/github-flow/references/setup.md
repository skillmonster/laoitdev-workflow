# Setup

## Install the skill

```bash
# per repo
npx skills@latest add ./github-flow

# or globally, for every repo on this machine
npx skills@latest add ./github-flow -g
```

Cursor loads skills from `.agents/skills/`, and also reads `.claude/skills/`
and `~/.claude/skills/` for compatibility. Claude Code reads `.claude/skills/`.
Either way `/github-flow` becomes available in agent chat.

## Wire it into a repo — one command

From inside the target repo:

```bash
<plugin-root>/skills/github-flow/scripts/init-repo.sh
```

That does everything: copies the calculator, release workflow, PR template and
commit lint into place; seeds the first version tag if there is none; and
applies branch protection through `gh`. It detects whether the repo is worked
on by one person or several (from the last year of commit authors) and picks
the merge strategy to match.

```bash
./init-repo.sh --dry-run    # show what it would do, change nothing
./init-repo.sh --yes        # no prompts, for rolling out across many repos
./init-repo.sh --solo       # force the one-person profile
./init-repo.sh --team       # force the multi-person profile
```

Re-running is safe — anything already present is skipped, so it can be used to
top up a repo that was set up before a later version of this skill.

Two steps touch the remote and will ask first: pushing the seed tag, and
changing branch protection. Use `--dry-run` if you want to see them before
committing to anything.

Then commit the wiring:

```bash
git add -A && git commit -m "chore(ci): add versioning pipeline"
```

### What it cannot do for you

Open `references/breaking-changes.md` and adjust it for this repo. It was
written from a generic stack, so it knows about the consumers visible in the
code — it cannot know about another team calling your API, a scheduled job
that depends on a response shape, or an integration nobody documented. Those
have to be added by someone who knows they exist.

This is the only manual step, and skipping it is how a breaking change ships
as a minor.

## Optional companion skill

`github-flow` works standalone. If you also want general git craft — atomic
commits, change sizing, worktrees for parallel agents, bisect, pre-commit
secret scanning — this skill deliberately does not cover those and defers to:

```bash
npx skills@latest add addyosmani/agent-skills -s git-workflow-and-versioning -g
```

Install the single skill rather than the whole repo; it contains many, and all
of their descriptions sit in context every session.

Not required. Skip it, use `github-flow` for a couple of weeks, and add it only
if you find the agent's commits are sloppy in ways nothing here catches.

## Enforce commit format in CI

The version calculator silently ignores commits it cannot parse — a
`fix:` typed as "fixed the thing" produces no patch bump and nobody notices
until a released version is missing a fix. Catch it at PR time:

```yaml
# .github/workflows/lint-pr.yml
name: lint-pr
on:
  pull_request:
    types: [opened, edited, synchronize]
permissions:
  pull-requests: read
jobs:
  title:
    runs-on: ubuntu-latest
    steps:
      - uses: amannn/action-semantic-pull-request@v5
        env:
          GITHUB_TOKEN: ${{ secrets.GITHUB_TOKEN }}
```

**Only when there is no `develop` branch.** With one, project-level "always
squash" forces it on the release merge too, collapsing a whole release into a
single commit and breaking the version calculation — see
`references/environment-branches.md`. Use GitLab's `default_on`, or on GitHub
leave merge commits allowed, so the release merge can opt out.

Set the repo to **squash merge only**, with the squash commit message taken
from the PR title. Then the PR title *is* the commit that reaches `main`, and
linting the title is enough — individual commits on the branch can stay messy.
For a team of three or more this is the single highest-leverage setting.

**Exception — a repo one person works in.** Squashing there destroys a clean
incremental history for no gain, since there is no messy history to hide.
Allow merge commits or rebase instead, keep the commits atomic by hand, and
lint commit messages rather than the PR title:

```yaml
      - uses: webiny/action-conventional-commits@v1.3.0
```

Settings → General → Pull Requests (three or more people):

- Allow squash merging: on, default message = *pull request title*
- Allow merge commits: off
- Allow rebase merging: off
- Automatically delete head branches: on

## Protect main — this is what makes the gate real

Merging to `main` deploys to production, so `main` needs a ruleset. Without
it the approval step is a habit, and habits lapse at 2am under pressure.

Settings → Rules → Rulesets → New branch ruleset, targeting `main`:

- **Require a pull request before merging** — 1 approval
- **Dismiss stale approvals when new commits are pushed** — otherwise someone
  approves, the author pushes something else, and it merges unreviewed
- **Require status checks to pass** — the PR title lint, plus build and tests
- **Require branches to be up to date before merging**
- **Block force pushes**
- **Restrict deletions**

Or via CLI:

```bash
gh api -X PUT repos/:owner/:repo/branches/main/protection \
  --input - <<'JSON'
{
  "required_pull_request_reviews": {
    "required_approving_review_count": 1,
    "dismiss_stale_reviews": true
  },
  "required_status_checks": { "strict": true, "contexts": ["lint-pr"] },
  "enforce_admins": false,
  "restrictions": null
}
JSON
```

**On a repo where one person writes everything**, GitHub will not let an
author approve their own PR — which is the point. The lead approves. Leave
`enforce_admins` off so there is a documented way through when production is
down and the approver is asleep; using it should feel like breaking glass,
and the next PR should explain why.

Two people on split repos: each approves the other's. Do not add the author to
their own required-reviewer list to make the numbers work — a gate that
approves itself is not a gate.

## Adopting in a repo that already has history

Do not rewrite history. Start the contract from today:

1. Tag current `main` with where you believe you are: `git tag v1.0.0` (or
   `v0.1.0` if the product is not stable yet). This is the only version number
   a human ever chooses.
2. Push the tag. Everything computed from here forward is derived from it.
3. Add the workflow and the PR template.
4. Announce the commit format to the team before enabling the PR title lint,
   not after.

## Rolling out to a team

Three things, in this order:

1. **Squash merge + PR title lint.** Mechanical, no training needed, and it
   makes the rest work whether or not people read the docs.
2. **The breaking-change checklist.** Put it in the PR template so it gets
   answered rather than remembered. This is the part that needs judgment and
   the part worth discussing in review.
3. **The scopes.** Agree on a short list per repo — `api`, `web`, `db`,
   `auth`, `deploy` plus a few domain ones — and write them in the repo's
   `CONTRIBUTING.md`. An open-ended scope vocabulary produces a changelog
   nobody can group.

Expect the first month to produce arguments about whether something is
breaking. That is the system working. The argument used to happen after
deploy.

## Multiple repos with a shared module

If a Go module in one repo is imported by others, that module is a consumer-
facing artifact and needs its own version and its own stricter checklist —
every exported signature change is breaking. Tag it with a prefix
(`sdk/v0.3.0`) and run the calculator with `--prefix sdk`.

Consuming repos then pin it, and upgrading it is itself a commit in the
consuming repo — `chore(deps): bump sdk to v0.3.0`, or `feat(deps):` if the
upgrade exposes new capability to that repo's own consumers.

## Team size and the merge strategy

`main` is protected in every repo and every merge is approved by a human where
one exists. That does not scale down. What scales down is how much the
approver reads and how much ceremony surrounds it.

| | Solo repo | 2 people, split repos | 3+ |
| --- | --- | --- | --- |
| PR before merge | only if someone else approves | yes | yes |
| Approver | a lead, if one exists | the other developer | anyone but the author |
| PR body | version + breaking + deploy notes | full template | full template |
| Squash-merge only + title lint | optional | recommended | yes |
| Where the risk lives | approver has zero context | the API contract between repos | conflicts, drift |

**Solo repo with a separate approver.** The author knows everything, the
approver knows nothing. The PR body is the entire handover. Keep it short but
never skip breaking-change and deploy notes.

**Solo repo where the author is the only maintainer.** There is no approver,
so there is no gate — say that plainly rather than staging a self-approved PR
and calling the repo protected. Move the rigour to `/github-flow release`; see
`references/manual-deploy.md`.

**Two people, backend and frontend in separate repos.** The riskiest of the
three: the API is a contract between two release cycles and nothing at compile
time catches a mismatch. Never trim the API section of the checklist. See
`references/repo-layouts.md`.

**3+.** Turn on squash-merge-only and PR title lint — unless the repo has a
`develop` branch, in which case squash may be offered but never forced.

Three things stay identical across every repo regardless of size: commit
format, tag format, and the meaning of major/minor/patch. Process flexes;
format does not.
