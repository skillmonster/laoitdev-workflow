# Manual deploys, no CI

When deploys are manual and there is no pipeline, most of the machinery in
this skill is dead weight. What survives is the part that answers, at 2am,
eight months from now: *what is running in production, and what do I roll back
to?*

## What to drop

| Thing | Why it goes |
| --- | --- |
| `check:approval` CI job | Fails permanently when the author is the only maintainer |
| Automated `release:tag` | Nothing should tag on your behalf if you deploy by hand |
| "Pipelines must succeed" merge check | No pipeline to succeed |
| Required approvals | Approving your own MR is theatre, not review |
| PR/MR for every change | With no second reader, the PR body has no audience |
| Squash-merge-only | Nobody else's messy history to hide |

Run `init-repo.sh --no-ci` and it omits all the pipeline files.

**Be honest about the approval gate.** Earlier advice in this skill assumes
someone other than the author signs off. When that person does not exist, the
gate is not weakened — it is absent. Do not simulate it with a self-approved
MR and call the repo protected; that produces a false sense of a control that
was never there. Put the rigour at the deploy step instead, where a real
decision is being made.

## What matters more without CI

**The tag is the only record of what shipped.** With a pipeline, you can dig
through run logs to find which commit produced a deployment. Without one, an
untagged deploy is unrecoverable knowledge — you will be reading `git log` and
guessing. Tag *before* every deploy, without exception.

**The version must reach runtime.** `references/version-plumbing.md` matters
more here than anywhere else. A `GET /version` endpoint and a version in the
UI footer are how you confirm the deploy actually landed, and how you tell a
stale-cache problem from a real bug. Manual deploys fail halfway more often
than automated ones.

**Nothing catches a bad change either.** No reviewer, no pipeline. The moment
before committing is the only review, so it has to be a real one: read the
diff, stage deliberately rather than with `git add -A`, and use
`/github-flow review` for a second reading. An agent that stages and commits
in one motion has removed the last checkpoint — that is a bug, not a
convenience.

**Nothing catches a malformed commit.** No lint job means the version
calculator can silently skip a `fix` that was typed as "fixed the thing". Run
`/github-flow status` before tagging and read the malformed-commit warning —
it is the only thing standing in for CI.

## The flow

```
work on main (or a short branch, merged locally)
        │
        ├─ /github-flow review      ← the only reading this code gets
        │     you stage what you accept
        │
        ├─ /github-flow commit      ← proposes a message, waits for yes
        │
        └─ ready to deploy?
              │
              ├─ /github-flow release   ← the gate. Everything happens here.
              │     walks the breaking-change checklist
              │     computes the version
              │     writes the changelog entry
              │     tags, after you confirm
              │
              └─ deploy that tag, not "latest main"
```

Branches are optional at this size. A branch per issue is still worth it for
anything that takes more than an afternoon, because it keeps `main`
deployable while the work is half-done — which is the whole reason `main` is
special. For a one-line fix, commit straight to `main`.

## `/github-flow release` is the gate

This is where the rigour lives now. It is the last moment before change
reaches real users, and the only moment when someone is deliberately deciding
to ship. Before tagging:

1. **Walk `references/breaking-changes.md`** against everything since the last
   tag — not just the last commit. Several commits are shipping at once.
2. **Name what the deploy needs.** Migration to run, env var to add, service
   to restart, cache to clear. Write it into the changelog entry, because at
   2am the changelog is what you will read.
3. **Name the rollback.** Which tag do you go back to, and does the migration
   reverse? If it does not, say so out loud before tagging, not after.
4. **Confirm the version**, then tag and push.

The value of the discarded PR body has not disappeared — it has moved into the
changelog entry and the tag annotation. Those are read by future-you, who is
effectively a different person with none of today's context.

## Deploying the tag

```bash
git tag -a v1.4.0 -m "v1.4.0"
git push origin v1.4.0
git checkout v1.4.0            # deploy from here, not from main
```

Then build with the version baked in:

```bash
VERSION=$(git describe --tags --exact-match)
go build -trimpath -ldflags "-X main.version=$VERSION" -o bin/api ./cmd/api
```

On Coolify, point the deployment at the tag rather than the branch. Deploying
a branch means you cannot reproduce what shipped, and cannot roll back to a
known point — you can only roll *forward* and hope.

## When some projects do have auto-deploy

Keep the same commit format and the same calculator everywhere. The only thing
that differs is who runs the tagging: a pipeline on the automated projects,
you on the manual ones. Both call `scripts/next-version.sh`, so both produce
the same number from the same history, and someone moving between projects
does not have to relearn anything.

Do not let the automated ones drift into a different commit vocabulary just
because a tool is reading it. That is how two projects in one company end up
with incompatible histories.
