# GitLab

Everything in this skill applies to GitLab. Four things change: the vocabulary,
the CLI, how the gate is enforced, and how CI gets permission to push a tag.

## Vocabulary

| GitHub | GitLab |
| --- | --- |
| Pull Request (PR) | Merge Request (MR) |
| `gh` | `glab` |
| Actions workflow | `.gitlab-ci.yml` job |
| Branch protection rules | Protected branches + merge checks |
| `.github/pull_request_template.md` | `.gitlab/merge_request_templates/Default.md` |
| Sub-issues | Linked issues / child items |

The skill's commands are unchanged — `/github-flow pr` opens an MR. Nothing
about branch naming, commit format or version calculation differs.

## The approval gate is not free

**This is the difference that matters.** On GitLab Free, approvals exist but
are advisory: anyone with Developer role can approve, and an unapproved MR
still merges. Required approvals — the kind that actually block — are Premium
and Ultimate only.

So on Free, "1 approval required" cannot be configured. It has to be enforced
through a pipeline job instead, because **merge checks that require a green
pipeline *are* available on Free**.

The mechanism in `assets/gitlab-ci.yml`:

1. `check:approval` runs on merge request events, queries the approvals API,
   and fails if nobody other than the author has approved.
2. Settings → Merge requests → Merge checks → **Pipelines must succeed**.
3. A red pipeline blocks the merge button. The approval is now load-bearing.

Be honest about what this is: a convention with teeth, not a permission
boundary. Anyone with write access can edit `.gitlab-ci.yml` and remove the
job. For a team that agreed to the process it is enough; for a team that needs
to be *prevented*, it is not, and that is what Premium buys.

The job needs `RELEASE_TOKEN` to read the API. On Premium or Ultimate, delete
the job and configure a real approval rule under Settings → Merge requests.

## CI cannot push tags with the default token

`CI_JOB_TOKEN` can clone the repository but cannot push to it or create tags.
Every first attempt at automated releases fails here.

Create a **Project access token**:

- Settings → Access tokens → Add new token
- Role: Maintainer
- Scopes: `write_repository`, `api`

Then Settings → CI/CD → Variables → add `RELEASE_TOKEN` with **Masked** and
**Protected** both on. Protected matters — it restricts the token to protected
branches and tags, so an untrusted branch cannot read it.

The push then uses:

```
https://oauth2:${RELEASE_TOKEN}@${CI_SERVER_HOST}/${CI_PROJECT_PATH}.git
```

**Self-managed note.** On a self-hosted instance, project access tokens can be
disabled instance-wide by an administrator. If the setting is missing, a group
access token or a deploy token with `write_repository` works the same way.

## Shallow clone breaks the version calculation

GitLab clones to a depth of 20 by default. The last tag is usually older than
that, so `next-version.sh` sees no previous tag and computes a first release
every time — quietly, with no error.

```yaml
variables:
  GIT_DEPTH: 0
```

This is the GitLab equivalent of `fetch-depth: 0` in Actions, and it is not
optional.

## Protected branches

Settings → Repository → Protected branches, on the default branch:

- **Allowed to merge:** Maintainers
- **Allowed to push and merge:** No one — this is what forces every change
  through an MR
- **Allowed to force push:** off

Then Settings → Merge requests → Merge checks (all available on Free):

- Pipelines must succeed
- All threads must be resolved
- Prevent merge unless the source branch is rebased *(optional; the equivalent
  of "require branches to be up to date")*

## Squash

Settings → Merge requests → Squash commits when merging:

| Team | Setting |
| --- | --- |
| 3+ people | **Require** |
| Solo repo | **Do not allow** — keep the incremental history |

With Require, also tick "Default to merge request title for squash commit
message" so the MR title becomes the commit that reaches the default branch.
The `lint:commits` job then still applies to the branch commits, which is
belt and braces; you can drop it if the title is what matters.

## Merge request template

```
.gitlab/merge_request_templates/Default.md
```

Same content as the PR template. GitLab picks it up automatically for new
MRs, and additional named templates in that directory appear in a dropdown.

## glab equivalents

```bash
glab auth login                      # gh auth login
glab issue view 47                   # gh issue view 47
glab mr create --fill                # gh pr create
glab mr view --web
glab ci status                       # gh run list
glab release create v1.4.0 --notes-file release_notes.md
```

`glab` reads `GITLAB_HOST` for self-managed instances, or configure it once
with `glab config set -g host gitlab.example.com`.

## Issue references in commits

GitLab closes issues from commit messages the same way, with a wider
vocabulary (`Closes`, `Fixes`, `Resolves`). Keep using `Refs #47` in commit
bodies for traceability without auto-closing, and put `Closes #47` in the MR
description so the issue closes on merge rather than on each commit.

For issues in another project: `Closes group/project#47`.

## What does not change

Branch naming, commit format, the version calculator, the breaking-change
checklist, where the version number lives in Go/Vite/Next, and one version per
deployable unit. All identical. Only the plumbing around them differs.
