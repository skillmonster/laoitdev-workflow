# Repo layouts: backend and frontend

Two layouts, two different problems. Both assume manual deploys.

The rule underneath both: **one version per thing you deploy.** What changes is
how many things that is.

---

# Layout A — one repo, both sides

```
asset-system/
├── api/          Go + Fiber
├── web/          React + Vite
├── scripts/next-version.sh
└── CHANGELOG.md
```

One tag. One version. Both artifacts carry it.

## Why one version, not two

They deploy together and change together. A single `v1.4.0` is a fact anyone
can state — including to a government client reading a handover document. Two
versions create a compatibility matrix that nobody maintains and everybody
eventually guesses at.

Use commit scopes to keep the changelog readable:

```
feat(api): add cross-district transfer endpoint
feat(web): add transfer approval screen
fix(db): backfill missing unit_id on legacy rows
```

The scope groups the changelog. It does **not** produce separate versions.

## Building both from one tag

```bash
#!/usr/bin/env bash
# scripts/build-release.sh — run after tagging, before deploying
set -euo pipefail

VERSION="$(git describe --tags --exact-match 2>/dev/null)" || {
  echo "HEAD is not tagged. Tag first: /github-flow release" >&2
  exit 1
}
COMMIT="$(git rev-parse --short HEAD)"
BUILT="$(date -u +%Y-%m-%dT%H:%M:%SZ)"

echo "Building $VERSION ($COMMIT)"

( cd api && go build -trimpath \
    -ldflags "-s -w -X main.version=$VERSION -X main.commit=$COMMIT -X main.date=$BUILT" \
    -o ../bin/api ./cmd/api )

( cd web && APP_VERSION="$VERSION" GIT_COMMIT="$COMMIT" yarn build )

echo "$VERSION" > bin/VERSION
```

The `--exact-match` is the point: it refuses to build from an untagged commit.
That single line prevents the most common manual-deploy failure, which is
deploying something that cannot afterwards be identified.

## What the breaking-change checklist means here

The **API section mostly does not apply** — both sides move in one commit, so
a renamed field is fixed on both sides before it ever ships. Do not spend time
on it.

One exception, and it is the one that actually bites: **the deploy boundary**.
A user with a tab open from the previous version is running old JavaScript
against the new API. That is a genuine consumer, and it breaks the same way a
third-party client would. Handle it with the `version.json` poll described in
`version-plumbing.md`, and treat a response-shape change as breaking *for that
tab* even though it is not breaking for the repo.

Everything else — database, auth, config, deployment — applies in full.

## Deploy order

Both at once, from the same tag. If they must be sequential, backend first
when the change is additive, frontend first when the backend is removing
something the frontend still calls.

---

# Layout B — separate repos

```
shop-api/      tagged v2.3.1
shop-web/      tagged v1.8.0
```

Two versions, independently bumped. **This is the riskier layout**, more so
than a large team in one repo, because the API is now a real contract between
two release cycles and nothing at compile time catches a mismatch.

## Before committing to it

Split only if at least one is true:

- They genuinely deploy independently — one ships without the other
- The API has consumers beyond this frontend
- Different people own them and release on different schedules

If none holds, merging the repos eliminates this entire class of breakage,
because both sides move in one commit. The cost is one slightly more
complicated build. It is usually worth paying.

## The compatibility problem

Nothing warns you when `shop-web@1.8.0` is deployed against `shop-api@2.4.0`
and the endpoint it needs changed. You find out from a user.

**Record what the frontend was built against.**

```ts
// vite.config.ts
define: {
  __APP_VERSION__: JSON.stringify(process.env.APP_VERSION ?? '0.0.0-dev'),
  __API_EXPECTED__: JSON.stringify(process.env.API_VERSION ?? 'unknown'),
}
```

```bash
API_VERSION=2.3.1 APP_VERSION=1.8.0 yarn build
```

**Check it at boot.**

```ts
type VersionInfo = { version: string };

function isVersionInfo(value: unknown): value is VersionInfo {
  if (typeof value !== 'object' || value === null) {
    return false;
  }
  const { version } = value as Record<string, unknown>;
  return typeof version === 'string';
}

export async function checkApiCompatibility(): Promise<void> {
  const res = await axiosInstance.get<unknown>('/version');
  if (!isVersionInfo(res.data)) {
    return;
  }

  const [expectedMajor] = __API_EXPECTED__.split('.');
  const [actualMajor] = res.data.version.split('.');

  if (expectedMajor !== actualMajor) {
    console.error(
      `API major version mismatch: built against ${__API_EXPECTED__}, running ${res.data.version}`,
    );
  }
}
```

Compare the major only. Minor and patch are backward-compatible by definition —
if they are not, the version was wrong, and that is a different bug. Log it
rather than blocking the app; a false positive that locks users out is worse
than the mismatch.

This turns "the screen is blank and I do not know why" into a line in the
console that names the cause. That is most of the value.

## Which to deploy first

Derive it from what the change does, not from habit:

| The API change | Deploy first |
| --- | --- |
| Adds a field or endpoint | API — the frontend can then start using it |
| Removes or renames a field | Frontend — stop calling it, then remove it |
| Changes a field's meaning | Neither; use expand–contract instead |

That last row is the one people get wrong. A field whose meaning changed while
its name stayed cannot be sequenced safely — there is no ordering where both
sides agree. Add the new field alongside the old, move the frontend, then
remove the old field in a later, deliberately breaking release.

## Keep a record of what is deployed together

With manual deploys and no pipeline, nothing else knows. One file, in whichever
repo you look at first:

```markdown
# Deployed — production

| Date       | shop-api  | shop-web  | Notes                        |
|------------|-----------|-----------|------------------------------|
| 2026-08-14 | v2.3.1    | v1.8.0    | transfer approval            |
| 2026-07-02 | v2.3.0    | v1.7.2    | migration 0014, not reversible |
```

Two minutes per deploy. It is the difference between rolling back in five
minutes and reconstructing history from memory while the system is down.

## Cross-repo work

When a change spans both, open both MRs and link each to the other, and say in
each which version of the counterpart it expects. Reference issues across
projects with `Closes group/project#47`.

Neither MR is complete on its own — note that in both, so whoever picks one up
does not deploy half a change.

---

## Summary

| | One repo | Two repos |
| --- | --- | --- |
| Tags | one | two, independent |
| API breaking changes | mostly impossible | the main risk |
| Compatibility tracking | not needed | boot-time major check + deployment log |
| Deploy | both from one tag | ordered by what the change does |
| Changelog | one, grouped by scope | one per repo |
| Extra work per release | none | recording the pairing |

If you are choosing now and both sides ship together: one repo.
