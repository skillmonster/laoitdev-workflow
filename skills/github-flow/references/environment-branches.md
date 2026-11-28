# Environment branches: develop and main

```
develop ──●──●──●──●──●────────  → deployed to demo/test
                    │
main ───────────────●──────────  → deployed to production, tagged here
                  v1.3.0
```

`develop` is where the test team and the client see things. `main` is
production. Work lands on `develop`, gets tested, then merges to `main`.

This is not Git Flow. There is no `release/*`, no `hotfix/*`, and no branch
whose only job is to hold a version number. It is one extra long-lived branch
that maps to one extra environment, and it is a legitimate model when someone
other than the author has to sign off before production.

## Where the version lives

**Tag on `main` only.** A tag means "this is in production". Tagging `develop`
would make the tag mean two different things depending on which branch you
found it on, and version numbers stop being useful the moment they are
ambiguous.

`scripts/next-version.sh` run on `main` behaves exactly as documented
elsewhere. Nothing about the calculation changes.

## Identifying a develop build

Two options. Pick one and use it consistently.

**Option 1 — no extra tags.** `git describe` already answers the question:

```bash
git describe --tags --dirty
# v1.2.3-4-gab12cd   four commits past v1.2.3, at ab12cd
```

Enough to reference a build in a bug report, and it costs nothing.

**Option 2 — release candidates.** Better when the test team runs formal
rounds, or when a client is being shown something and "we are testing 1.3.0-rc.2"
is more legible than a commit hash:

```bash
scripts/next-version.sh --pre rc     # 1.3.0-rc.2
git tag -a v1.3.0-rc.2 -m "rc.2"
git push origin v1.3.0-rc.2
```

The counter tracks the target version. If a `feat` lands while the target was
`1.2.4`, the target becomes `1.3.0` and the counter restarts at `rc.1` — the
number always describes what is being tested toward.

Release tags ignore pre-release tags entirely, so `v1.3.0-rc.7` on `develop`
never affects what `main` computes.

## Merging develop into main

**Use `--no-ff`. Never squash.**

```bash
git switch main
git merge --no-ff develop -m "chore(release): merge develop"
```

Squashing here destroys the release. Ten commits containing three `feat`s and
five `fix`es collapse into one subject, so the calculator sees one change, the
version comes out wrong, and the changelog loses everything.

The rule differs by merge direction:

| Merge | Strategy |
| --- | --- |
| `feat/42-…` → `develop` | squash is fine — one issue, one commit |
| `develop` → `main` | `--no-ff` merge, always |

`--no-ff` also leaves a merge commit that marks where each release batch
entered production, which is genuinely useful when reading history later.

## The failure mode: drift

Environment branches fail one way. Something reaches `main` without going
through `develop`, or sits in `develop` for months and never reaches `main`.
The two branches diverge quietly, and nobody can say what production is
missing.

The dangerous direction is **main ahead of develop**, and it happens the same
way every time: production breaks at 2am, someone commits the fix straight to
`main` because that is what is on fire, and `develop` never receives it. Next
release, the fix is either reverted or produces a conflict nobody understands.

Check both directions before every release:

```bash
git fetch origin
echo "In develop, not yet in main:"
git log --oneline origin/main..origin/develop
echo "In main, NOT in develop  ← must be empty:"
git log --oneline origin/develop..origin/main
```

The second list should always be empty. If it is not, merge `main` back into
`develop` before doing anything else.

**If production must be fixed immediately**, the honest sequence is: branch
from `main`, fix, merge to `main`, tag, deploy — then immediately merge `main`
into `develop`. That last step is the one that gets skipped, and skipping it is
what makes the bug come back.

Never cherry-pick between the two branches to keep them level. Cherry-picking
creates commits with identical content and different hashes, so git no longer
knows they are the same change and the next merge conflicts on it.

## The handoff: make the sign-off point at a tag

The test team tests what is deployed to demo, then says "ready for
production". The question nobody asks out loud is: **ready meaning what,
exactly?** If the answer is "develop", the approval names a moving target. Any
commit merged between the sign-off and the release ships unreviewed, and
"but we tested it" turns out to be true and irrelevant at the same time.

Freezing `develop` is one answer, but it stops everyone else working and in
practice the freeze gets broken.

The lighter answer is to make the approval refer to something that cannot
move:

```bash
# handing over to test
scripts/next-version.sh --pre rc      # 1.3.0-rc.2
git tag -a v1.3.0-rc.2 -m "rc.2"
git push origin v1.3.0-rc.2
```

Tell the test team the build is `v1.3.0-rc.2` and ask them to report against
that. Their sign-off is then "rc.2 is approved", which is a fact about a
specific tree.

```bash
# releasing
git switch main
git merge --no-ff v1.3.0-rc.2 -m "chore(release): rc.2, approved by test"
```

**Merge the tag, not the branch.** If `develop` has moved on, those commits
stay where they are and go into the next round — which is correct, not a
problem to work around. Nothing untested reaches production, and nobody had to
stop working.

Two rules that keep this honest:

- **Never re-tag an rc number.** If a fix is needed after rc.2, it becomes
  rc.3. Reusing rc.2 means two different builds share a name, and every past
  test report becomes ambiguous.
- **Every fix during a test round is a new rc**, even a one-line one. That is
  cheap; a wrong assumption about what was tested is not.

If the team prefers not to tag rcs at all, the same discipline works with a
commit hash — write it in the handover message and merge that hash. The tag is
just a friendlier name for the same idea.

## Breaking changes and the demo environment

The demo environment has its own consumers — the test team's saved data, the
client's expectations from last week's demo, any integration pointed at it.
A change that is breaking for production is breaking for demo first, and you
find out there. That is the point of having it.

But note it in the changelog when it happens. A migration that had to be run
by hand on demo will have to be run by hand on production too, and the demo
run is the rehearsal — write down what it took.

## Coolify

Point the demo deployment at the `develop` branch and the production
deployment at **tags**, not at `main`. Deploying `main` by branch means the
production build cannot be reproduced later and cannot be rolled back to a
known point.

```bash
git checkout v1.3.0     # deploy from here
```

## Landing a feature on develop

`/github-flow merge` does this. It decides squash from the branch's commit
subjects rather than asking: a single commit or a set of clean conventional
commits is kept with `--no-ff`; a branch carrying `wip`, `fixup` or `typo`
noise is squashed into one conventional commit.

It refuses to target `main`. Releases merge the approved rc tag, not the
branch, and that path is `/github-flow release`.

It never tags. After merging it reports how far `develop` has moved past the
last rc, so the decision to hand a build to testers stays a deliberate one.

## Working with a test team

**Roles.** Testers need **Reporter**, not Guest. A Guest can apply labels only
at the moment they create an issue and cannot change them afterwards — so a
`needs-retest` label can never be cleared, and the loop stalls. Reporter can
read the code and manage labels on issues but cannot push.

Anyone can close and reopen an issue they authored themselves, whatever their
role, which is what makes the rule below workable.

**Who closes an issue.** Whoever opened it.

| Opened by | Closed by |
| --- | --- |
| You, from a plan | You, on merge |
| A tester | The tester, after retesting |

Closing a tester's bug when you merge the fix announces on their behalf that
the problem is gone, before they have looked. If it turns out not to be fixed,
the issue gets reopened and the history becomes noise. Use `needs-retest` to
hand it back instead.

**Labels worth having.** Two:

```
bug            applied by the tester when reporting
needs-retest   applied by you after the fix reaches develop
```

Resist adding `retest-passed`. Closing the issue already says that, and a
label duplicating open/closed state is one more thing to keep in sync for no
gain.

**Retest loop.**

```
tester finds a defect on v1.3.0-rc.1  →  opens #52 with `bug`
/github-flow start 52                 →  fix/52-…
/github-flow merge                    →  lands on develop, labels #52 needs-retest
/github-flow rc                       →  v1.3.0-rc.2, listing what it addresses
tester retests #52 on rc.2            →  closes it, or comments and the loop repeats
```

Always name the rc when handing work back. "Retest on develop" is not a
testable instruction: develop may have moved since the fix landed, and a new
problem then cannot be attributed to anything in particular.

**Defects found inside the release cycle** — a bug in a feature that has not
shipped yet — are real commits and belong in the history, but they are
invisible to users and should be left out of the changelog. See
`/github-flow release`.
