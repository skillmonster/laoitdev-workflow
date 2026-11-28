#!/usr/bin/env bash
# Wire this repo for versioned releases, in one command.
#
# Run from inside the target repo:
#   <github-flow skill folder>/scripts/init-repo.sh
#
# Copies the calculator and CI workflow in, seeds the first tag, and applies
# branch protection. Safe to re-run — it skips anything already in place.
#
#   --dry-run   show what would happen, change nothing
#   --yes       skip confirmations (for scripted rollout across repos)
#   --solo      one-person repo: keep merge commits, lint commit messages
#               instead of the PR title (auto-detected if not passed)
#   --update    refresh the copied files to the skill's current versions;
#               leaves the tag and the repo settings alone
#   --gitlab / --github   force the platform (detected from the remote)
#   --no-ci     manual deploys: skip all pipeline files and merge checks

set -euo pipefail

SKILL_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
DRY=0; YES=0; SOLO=""; UPDATE=0; FORCE_PLATFORM=""; NO_CI=0

while [[ $# -gt 0 ]]; do
  case "$1" in
    --dry-run)    DRY=1; shift ;;
    --yes|-y)     YES=1; shift ;;
    --solo)       SOLO=1; shift ;;
    --team)       SOLO=0; shift ;;
    --update)     UPDATE=1; shift ;;
    --no-ci)      NO_CI=1; shift ;;
    --gitlab)     FORCE_PLATFORM=gitlab; shift ;;
    --github)     FORCE_PLATFORM=github; shift ;;
    -h|--help)    sed -n '2,19p' "$0"; exit 0 ;;
    *) echo "unknown option: $1" >&2; exit 2 ;;
  esac
done

say()  { printf '  %s\n' "$*"; }
step() { printf '\n\033[1m%s\033[0m\n' "$*"; }
warn() { printf '  \033[33m!\033[0m %s\n' "$*"; }
skip() { printf '  \033[90m·\033[0m %s\n' "$*"; }
ok()   { printf '  \033[32m✓\033[0m %s\n' "$*"; }
dim()  { printf '  \033[90m%s\033[0m\n' "$*"; }
dimcmd() { printf '  \033[90m$ %s\033[0m\n' "$*"; }

run() {
  if [[ $DRY -eq 1 ]]; then printf '  \033[90m$ %s\033[0m\n' "$*"; else eval "$@"; fi
}

confirm() {
  [[ $YES -eq 1 || $DRY -eq 1 ]] && return 0
  read -r -p "  $1 [y/N] " reply
  [[ "$reply" =~ ^[Yy]$ ]]
}

# ---------------------------------------------------------------- preflight

git rev-parse --git-dir >/dev/null 2>&1 || { echo "Not a git repository." >&2; exit 2; }
REPO_ROOT="$(git rev-parse --show-toplevel)"
cd "$REPO_ROOT"

[[ -f "$SKILL_DIR/scripts/next-version.sh" ]] || {
  echo "Cannot find the skill files. Run this script from where it was installed." >&2
  exit 2
}

REMOTE="$(git remote get-url origin 2>/dev/null || true)"
PLATFORM="$FORCE_PLATFORM"
if [[ -z "$PLATFORM" ]]; then
  case "$REMOTE" in
    *gitlab*) PLATFORM=gitlab ;;
    *github*) PLATFORM=github ;;
  esac
fi

# No remote, or a self-hosted host with a neutral name: ask rather than guess.
if [[ -z "$PLATFORM" ]]; then
  if [[ -f .gitlab-ci.yml ]]; then PLATFORM=gitlab
  elif [[ -d .github ]];    then PLATFORM=github
  elif [[ $YES -eq 1 || $DRY -eq 1 ]]; then PLATFORM=github
  else
    printf '\n  Cannot tell which platform this repo uses'
    [[ -n "$REMOTE" ]] && printf ' (remote: %s)' "$REMOTE"
    printf '.\n'
    read -r -p "  GitHub or GitLab? [github/gitlab] " PLATFORM
    PLATFORM="${PLATFORM:-github}"
  fi
fi
[[ "$PLATFORM" == "gitlab" || "$PLATFORM" == "github" ]] || {
  echo "Unsupported platform: $PLATFORM" >&2; exit 2; }

HAS_CLI=0
if [[ "$PLATFORM" == "github" ]]; then
  command -v gh >/dev/null 2>&1 && gh auth status >/dev/null 2>&1 && HAS_CLI=1
else
  command -v glab >/dev/null 2>&1 && glab auth status >/dev/null 2>&1 && HAS_CLI=1
fi

# A develop branch changes the squash decision: develop -> main must never be
# squashed, or a release collapses into one commit and the version is wrong.
# Project-level "always squash" would force it, so it must not be set.
HAS_DEVELOP=0
if git show-ref --verify --quiet refs/heads/develop \
   || git show-ref --verify --quiet refs/remotes/origin/develop; then
  HAS_DEVELOP=1
fi

# Auto-detect team size from the last year of history if not told.
if [[ -z "$SOLO" ]]; then
  AUTHORS=$(git log --since='1 year ago' --format='%ae' | sort -u | wc -l | tr -d ' ')
  if [[ "$AUTHORS" -le 1 ]]; then SOLO=1; else SOLO=0; fi
fi

step "Repository"
say "$(basename "$REPO_ROOT")  ($REPO_ROOT)"
say "Platform: $PLATFORM"
[[ $NO_CI -eq 1 ]] && say "CI: none — manual deploys"
if [[ "$SOLO" -eq 1 ]]; then
  say "Profile: solo — merge commits kept, commit messages linted"
elif [[ $HAS_DEVELOP -eq 1 ]]; then
  say "Profile: team with develop — squash allowed, not forced"
else
  say "Profile: team — squash-merge only, PR title linted"
fi
[[ $HAS_DEVELOP -eq 1 ]] && say "develop branch found — release merges must keep their commits"
[[ $DRY -eq 1 ]] && warn "dry run — nothing will change"

# ------------------------------------------------------------------- files

# Copy a file in, or refresh it when --update is passed.
place() {
  local src="$1" dst="$2"
  if [[ -f "$dst" && $UPDATE -eq 0 ]]; then
    skip "$dst already present"
    return
  fi
  if [[ -f "$dst" && $UPDATE -eq 1 ]]; then
    if cmp -s "$src" "$dst"; then skip "$dst already current"; return; fi
    run "cp '$src' '$dst'"
    ok "$dst (updated)"
    return
  fi
  run "cp '$src' '$dst'"
  ok "$dst"
}

step "1. Files"

run "mkdir -p scripts"
place "$SKILL_DIR/scripts/next-version.sh" scripts/next-version.sh
run "chmod +x scripts/next-version.sh"

if [[ "$PLATFORM" == "github" ]]; then
  run "mkdir -p .github"
  place "$SKILL_DIR/assets/pr-template.md" .github/pull_request_template.md

  if [[ $NO_CI -eq 1 ]]; then
    skip "no CI — skipping workflows"
  else
  run "mkdir -p .github/workflows"
  place "$SKILL_DIR/assets/release.yml" .github/workflows/release.yml

  if [[ -f .github/workflows/lint-commits.yml && $UPDATE -eq 0 ]]; then
    skip ".github/workflows/lint-commits.yml already present"
  elif [[ $DRY -eq 1 ]]; then
    dimcmd "write .github/workflows/lint-commits.yml"
  else
    if [[ "$SOLO" -eq 1 ]]; then
      cat > .github/workflows/lint-commits.yml <<'YAML'
name: lint-commits
on:
  pull_request:
    types: [opened, synchronize, reopened]
jobs:
  commits:
    runs-on: ubuntu-latest
    steps:
      - uses: actions/checkout@v4
        with: { fetch-depth: 0 }
      - uses: webiny/action-conventional-commits@v1.3.0
YAML
    else
      cat > .github/workflows/lint-commits.yml <<'YAML'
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
YAML
    fi
    ok ".github/workflows/lint-commits.yml"
  fi
  fi
else
  run "mkdir -p .gitlab/merge_request_templates"
  place "$SKILL_DIR/assets/pr-template.md" .gitlab/merge_request_templates/Default.md

  if [[ $NO_CI -eq 1 ]]; then
    skip "no CI — skipping .gitlab-ci.yml"
  elif [[ -f .gitlab-ci.yml && $UPDATE -eq 0 ]]; then
    warn ".gitlab-ci.yml already exists — not overwriting"
    say "Merge the release jobs in by hand from:"
    dim "  $SKILL_DIR/assets/gitlab-ci.yml"
  else
    place "$SKILL_DIR/assets/gitlab-ci.yml" .gitlab-ci.yml
  fi
fi

if [[ $UPDATE -eq 1 ]]; then
  step "Done"
  say "Files refreshed. Tag and repo settings left untouched."
  exit 0
fi

step "2. First tag"

EXISTING_TAG="$(git tag --list 'v[0-9]*' --sort=-v:refname | head -n1 || true)"
if [[ -n "$EXISTING_TAG" ]]; then
  skip "already tagged — latest is $EXISTING_TAG"
else
  say "No version tag yet. This is the only number a human ever picks."
  say "  v0.1.0  — still changing shape, not promising stability"
  say "  v1.0.0  — already in production, consumers depend on it"
  if [[ $YES -eq 1 || $DRY -eq 1 ]]; then
    SEED="v0.1.0"
  else
    read -r -p "  Which? [v0.1.0] " SEED
    SEED="${SEED:-v0.1.0}"
  fi
  if [[ ! "$SEED" =~ ^v[0-9]+\.[0-9]+\.[0-9]+$ ]]; then
    echo "  Not a valid tag: $SEED" >&2; exit 2
  fi
  if confirm "Tag current HEAD as $SEED and push it?"; then
    run "git tag -a '$SEED' -m 'Release $SEED'"
    if [[ $DRY -eq 1 ]]; then
      printf '  \033[90m$ git push origin %s\033[0m\n' "$SEED"
      ok "tagged $SEED"
    elif ! git remote get-url origin >/dev/null 2>&1; then
      ok "tagged $SEED locally"
      warn "no 'origin' remote — push it once the remote exists: git push origin $SEED"
    elif git push origin "$SEED" >/dev/null 2>&1; then
      ok "tagged $SEED and pushed"
    else
      ok "tagged $SEED locally"
      warn "push failed — run: git push origin $SEED"
    fi
  else
    warn "skipped — tag manually before the first release"
  fi
fi

# -------------------------------------------------------------- protection

step "3. Protecting the default branch"

if [[ $NO_CI -eq 1 && "$SOLO" -eq 1 ]]; then
  warn "Solo maintainer with manual deploys — skipping the approval gate."
  say "There is nobody but you to approve, and a self-approved merge request"
  say "is not review. Simulating it would only create a false sense of a"
  say "control that does not exist."
  say ""
  say "The rigour moves to /github-flow release instead: walk the"
  say "breaking-change checklist there, and always tag before you deploy."
  say "See references/manual-deploy.md."
  say ""
  say "Still worth doing by hand: block force pushes on the default branch,"
  say "so an accident cannot rewrite history you have already deployed from."

elif [[ "$PLATFORM" == "github" ]]; then
  if [[ $HAS_CLI -eq 0 ]]; then
    warn "gh not available or not authenticated — set this up in the web UI:"
    say "Settings → Rules → Rulesets → target main:"
    say "  require a PR with 1 approval"
    say "  dismiss stale approvals on new commits"
    say "  require status checks, block force pushes, restrict deletions"
  elif ! confirm "Protect main (1 approval, dismiss stale, no force push)?"; then
    warn "skipped"
  elif [[ $DRY -eq 1 ]]; then
    dimcmd "gh api -X PUT .../branches/main/protection"
  else
    if gh api -X PUT "repos/{owner}/{repo}/branches/main/protection" --input - >/dev/null <<'JSON'
{
  "required_pull_request_reviews": {
    "required_approving_review_count": 1,
    "dismiss_stale_reviews": true
  },
  "required_status_checks": { "strict": true, "contexts": [] },
  "enforce_admins": false,
  "restrictions": null,
  "allow_force_pushes": false,
  "allow_deletions": false
}
JSON
    then ok "main protected"
    else warn "could not apply — needs admin rights, or a private repo on a free plan"
    fi

    if [[ "$SOLO" -eq 0 && $HAS_DEVELOP -eq 1 ]]; then
      run "gh api -X PATCH 'repos/{owner}/{repo}' -F allow_squash_merge=true -F allow_merge_commit=true -F allow_rebase_merge=false -F squash_merge_commit_title=PR_TITLE -F delete_branch_on_merge=true >/dev/null 2>&1 || true"
      ok "squash available for feature merges, merge commits kept for releases"
      say "Squash feature branches into develop; never squash develop into main."
    elif [[ "$SOLO" -eq 0 ]]; then
      run "gh api -X PATCH 'repos/{owner}/{repo}' -F allow_squash_merge=true -F allow_merge_commit=false -F allow_rebase_merge=false -F squash_merge_commit_title=PR_TITLE -F delete_branch_on_merge=true >/dev/null 2>&1 || true"
      ok "squash-merge only, title from PR"
    else
      run "gh api -X PATCH 'repos/{owner}/{repo}' -F allow_merge_commit=true -F delete_branch_on_merge=true >/dev/null 2>&1 || true"
      ok "merge commits kept (solo profile)"
    fi
  fi

else
  # ------------------------------------------------------------- GitLab
  warn "On GitLab Free, approvals do NOT block a merge — required approvals"
  say "are a Premium feature. With CI, a pipeline job can stand in for one."
  say ""

  if [[ $HAS_CLI -eq 0 ]]; then
    warn "glab not available or not authenticated — configure in the web UI:"
    say "Settings → Repository → Protected branches on the default branch:"
    say "  Allowed to push: No one   Allowed to merge: Maintainers"
    say "  Allowed to force push: off"
  elif [[ $DRY -eq 1 ]]; then
    dimcmd "glab api -X POST projects/:id/protected_branches"
  else
    DEFAULT_BRANCH="$(git symbolic-ref --short HEAD 2>/dev/null || echo main)"
    glab api -X DELETE "projects/:id/protected_branches/$DEFAULT_BRANCH" >/dev/null 2>&1 || true
    if glab api -X POST "projects/:id/protected_branches?name=$DEFAULT_BRANCH&push_access_level=40&merge_access_level=40&allow_force_push=false" >/dev/null 2>&1; then
      ok "$DEFAULT_BRANCH protected — no force push"
    else
      warn "could not protect the branch — needs Maintainer or Owner"
    fi

    PIPELINE_GATE="true"; [[ $NO_CI -eq 1 ]] && PIPELINE_GATE="false"
    # always  = every MR squashed, including develop -> main. Wrong when a
    #           develop branch exists: it collapses a whole release.
    # default_on = ticked by default, but can be unticked for the release MR.
    if [[ "$SOLO" -eq 1 ]]; then SQUASH="never"
    elif [[ $HAS_DEVELOP -eq 1 ]]; then SQUASH="default_on"
    else SQUASH="always"
    fi
    glab api -X PUT "projects/:id?squash_option=$SQUASH&only_allow_merge_if_pipeline_succeeds=$PIPELINE_GATE&remove_source_branch_after_merge=true" >/dev/null 2>&1 \
      && ok "squash=$SQUASH, pipeline gate=$PIPELINE_GATE" \
      || warn "could not update project settings"
  fi

  if [[ $HAS_DEVELOP -eq 1 ]]; then
    say ""
    warn "develop -> main: untick 'Squash commits' on that merge request."
    say "Squashing a release collapses every feat and fix into one commit,"
    say "and the version calculator then sees a single change."
  fi

  if [[ $NO_CI -eq 0 ]]; then
    say ""
    warn "Two steps must be done by hand — the pipeline cannot tag without them:"
    say "1. Settings → Access tokens → project access token"
    say "     role Maintainer, scopes: write_repository, api"
    say "2. Settings → CI/CD → Variables → RELEASE_TOKEN = that token"
    say "     Masked: yes, Protected: yes"
    say ""
    say "CI_JOB_TOKEN cannot push tags. This is the usual first failure."
  fi
fi

step "4. Verify"

if [[ $DRY -eq 1 ]]; then
  printf '  \033[90m$ scripts/next-version.sh --verbose\033[0m\n'
elif [[ -x scripts/next-version.sh ]]; then
  scripts/next-version.sh --verbose 2>&1 | sed 's/^/  /' || true
fi

step "Next"
say "Commit the wiring:"
say "  git add -A && git commit -m 'chore(ci): add versioning pipeline'"
say ""
if [[ $NO_CI -eq 1 ]]; then
  warn "Manual deploys: tag before every deploy, and deploy the tag."
  say "  git checkout v1.4.0     not  git pull on main"
  say "An untagged deploy cannot be reproduced or rolled back to."
  say "Read references/manual-deploy.md."
  say ""
fi
warn "Read references/breaking-changes.md and adjust it for this repo."
say "It was written from a generic stack. Consumers it cannot see —"
say "another team calling this API, a scheduled job, an external"
say "integration — have to be added by someone who knows they exist."
say ""
say "Then try:  /github-flow status"
