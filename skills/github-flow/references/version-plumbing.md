# Where the version number lives

One rule underneath all of this: **the git tag is the source of truth.**
Everything below is about getting that tag into the artifact so a running
system can tell you what it is. Nothing below is a place where a human types a
number.

The distinction that decides everything else is **library vs application**:

- A **library** is consumed by a package manager. Its version is a contract,
  and the manifest is how the contract is published.
- An **application** is deployed. No package manager reads its manifest, so
  the manifest version is decoration — what matters is that the running
  process can report its own version.

---

**Contents**
- Go: ldflags, version package, /health
- React SPA (Vite): package.json, define, footer
- TanStack Start: define reaches the server, the browser and server functions
- Next.js: where Next.js reads the version
- The container: image tag and label
- Summary: one table of all places

## Go

### The manifest has no version field

This is the part people get wrong most often. `go.mod` declares the module
path and the versions of its *dependencies*. It never declares its own
version:

```go
module github.com/example-org/shop-api

go 1.27.3

require (
    github.com/gofiber/fiber/v2 v2.52.5  // <- dependency versions, not yours
)
```

The module's own version exists **only as a git tag**. `go get` reads tags
from the repository directly — there is no registry to publish to.

```bash
git tag v1.4.0 && git push origin v1.4.0   # this IS the release
```

Tags must carry the `v` prefix. `1.4.0` without it is invisible to the module
system.

### Major version ≥ 2 changes the import path

Go encodes the major version in the module path itself — "semantic import
versioning". Going to v2 is not just a tag:

```go
module github.com/example-org/shop-api/v2   // go.mod must change too
```

```bash
git tag v2.0.0
```

Consumers then `import "github.com/example-org/shop-api/v2/pkg/client"`. The
upside is that v1 and v2 can coexist in one build; the cost is that a major
bump is a real edit, not just a tag. v0 and v1 need no suffix.

For an application nobody imports, this rule is irrelevant — tag `v2.0.0` and
leave the module path alone.

### Multiple modules in one repo

Tag prefix = directory path:

```
repo/
├── api/     -> module .../api,  tagged  api/v1.4.0
└── sdk/     -> module .../sdk,  tagged  sdk/v0.3.0
```

This is what `next-version.sh --prefix api` produces.

### Getting the version into the binary

Two mechanisms, and you want both.

**`-ldflags -X` for the version** — the version comes from CI, not from the
source tree, so it cannot be stale:

```go
// cmd/api/main.go
package main

var (
    version = "dev"      // overwritten at build time
    commit  = "none"
    date    = "unknown"
)
```

```bash
go build -trimpath -ldflags "\
  -s -w \
  -X main.version=${VERSION} \
  -X main.commit=$(git rev-parse --short HEAD) \
  -X main.date=$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -o bin/api ./cmd/api
```

The `-X` path is `importpath.variableName`. If the vars live in an internal
package it becomes `-X github.com/example-org/shop-api/internal/build.Version=...`.
Only string variables can be set this way, and they must not be `const`.

**`runtime/debug.ReadBuildInfo()` for VCS data** — Go stamps commit hash, time
and dirty state into every binary automatically since 1.18, with no build
flags at all:

```go
import "runtime/debug"

func buildInfo() (revision string, dirty bool) {
    info, ok := debug.ReadBuildInfo()
    if !ok {
        return "unknown", false
    }
    for _, s := range info.Settings {
        switch s.Key {
        case "vcs.revision":
            revision = s.Value
        case "vcs.modified":
            dirty = s.Value == "true"
        }
    }
    return revision, dirty
}
```

Caveats worth knowing: stamping is skipped when building outside a VCS tree
(common in Docker builds that copy only source), and `-buildvcs=false`
disables it. `info.Main.Version` reports the real version only for binaries
installed via `go install module@version` — under plain `go build` it reads
`(devel)`, which is why `-X` is still the standard for applications.

### Exposing it

```go
app.Get("/version", func(c *fiber.Ctx) error {
    return c.JSON(fiber.Map{
        "version": version,
        "commit":  commit,
        "built":   date,
    })
})
```

Keep this separate from `/healthz`. Health is polled by the orchestrator and
should stay trivial; version is for humans debugging "which build is actually
running".

---

## TanStack Start

Start is built with Vite, so the Vite method above works and `package.json` `version` follows the same two strategies (CI writes it at release, or pin it and inject the real version). Checked on `@tanstack/react-start` 1.170.1 in a production build: with

```ts
// vite.config.ts
export default defineConfig({
  define: { __APP_VERSION__: JSON.stringify(process.env.APP_VERSION ?? '0.0.0-dev') },
  // ...
})
```

and `declare const __APP_VERSION__: string` in a `.d.ts` file, the value appeared in the **server-rendered HTML**, inside a **server function**, and in the **client bundle**. Use it in all three places without a second mechanism. The running server can report its version from a server route (for `/health`) that returns the constant. `VITE_`-prefixed variables reach only the browser build, and are fixed at build time, so the build step must receive `APP_VERSION`.

---

## React SPA (Vite)

### Where it lives

`package.json` `version` — by convention, even though nothing consumes it.
Two defensible strategies:

1. **CI writes it at release** (`npm pkg set version=$VERSION`), so the file
   mirrors the tag.
2. **Pin it at `0.0.0` forever** and inject the real version at build. This is
   honest — it stops anyone believing a stale number.

Either way, do not hand-edit it.

### Getting it into the bundle

The browser cannot read `package.json`, so the value must be baked in at build
time. Vite's `define` does static replacement:

```ts
// vite.config.ts
import { defineConfig } from 'vite';
import { execSync } from 'node:child_process';

const version = process.env.APP_VERSION ?? '0.0.0-dev';
const commit = process.env.GIT_COMMIT ?? execSync('git rev-parse --short HEAD').toString().trim();

export default defineConfig({
  define: {
    __APP_VERSION__: JSON.stringify(version),
    __APP_COMMIT__: JSON.stringify(commit),
    __BUILD_TIME__: JSON.stringify(new Date().toISOString()),
  },
});
```

Declare them so TypeScript knows about them:

```ts
// src/vite-env.d.ts
declare const __APP_VERSION__: string;
declare const __APP_COMMIT__: string;
declare const __BUILD_TIME__: string;
```

The alternative is any `VITE_`-prefixed environment variable, which Vite
exposes on `import.meta.env` automatically:

```bash
VITE_APP_VERSION=1.4.0 yarn build
```

```ts
const version = import.meta.env.VITE_APP_VERSION ?? 'dev';
```

`define` is better for values derived at build time; `VITE_` is better for
values that differ per environment. Both are compile-time — neither can change
without a rebuild, and both end up visible in the shipped bundle, so never put
a secret in either.

### The stale-chunk problem — the reason this matters for an SPA

A deployed SPA hashes its chunks. When a new build lands, a browser tab that
has been open since the previous deploy still holds the old `index.html`, and
its lazily-loaded chunks now 404. The user sees a blank route or a chunk load
error, and reloading fixes it — but they do not know to reload.

Emit a tiny unhashed file at the web root and poll it:

```json
{ "version": "1.4.0", "commit": "a1b2c3d" }
```

```ts
const CHECK_INTERVAL_MS = 5 * 60 * 1000;

export async function checkForNewBuild(): Promise<boolean> {
  const res = await fetch('/version.json', { cache: 'no-store' });
  if (!res.ok) {
    return false;
  }
  const deployed: unknown = await res.json();
  if (typeof deployed !== 'object' || deployed === null) {
    return false;
  }
  const { version } = deployed as Record<string, unknown>;
  return typeof version === 'string' && version !== __APP_VERSION__;
}
```

On a true result, show a non-blocking "a new version is available — reload"
prompt rather than reloading underneath someone mid-form. Pair it with a
global handler for dynamic-import failures, which are the same problem
arriving through a different door.

### Displaying it

Put version + short commit somewhere permanently visible but quiet — footer,
or a settings/about panel. When a user reports a bug, the first question is
which build they were on, and a screenshot answers it for free.

---

## Next.js

Same manifest story as any Node package: `package.json` `version`.

### Into the app

```js
// next.config.mjs
import pkg from './package.json' with { type: 'json' };

export default {
  env: {
    NEXT_PUBLIC_APP_VERSION: pkg.version,
    NEXT_PUBLIC_GIT_COMMIT: process.env.GIT_COMMIT ?? 'dev',
  },
  generateBuildId: async () => process.env.GIT_COMMIT ?? 'development',
};
```

`generateBuildId` is worth setting deliberately. Next generates a random build
ID per build otherwise, so two instances built from identical source disagree
about asset paths — which breaks any deployment running more than one replica
behind a load balancer during a rollout. Pinning it to the commit SHA makes
builds reproducible and keeps replicas consistent.

`NEXT_PUBLIC_*` values are inlined into the client bundle at build time. In a
server component you can skip the indirection and read the manifest directly,
since it never reaches the browser:

```tsx
import pkg from '../package.json' with { type: 'json' };

export default function Footer() {
  return <span>v{pkg.version}</span>;
}
```

On Vercel, `VERCEL_GIT_COMMIT_SHA` and friends are injected automatically —
map them into `env` rather than shelling out to git, since the build container
may not have the repository.

---

## The container

If the artifact is a Docker image, the tag and the OCI labels are part of the
version story, and Coolify surfaces them.

```dockerfile
ARG VERSION=dev
ARG COMMIT=none
ARG BUILD_DATE

LABEL org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.revision="${COMMIT}" \
      org.opencontainers.image.created="${BUILD_DATE}" \
      org.opencontainers.image.source="https://github.com/example-org/shop-api"
```

```bash
docker build \
  --build-arg VERSION="$VERSION" \
  --build-arg COMMIT="$(git rev-parse --short HEAD)" \
  --build-arg BUILD_DATE="$(date -u +%Y-%m-%dT%H:%M:%SZ)" \
  -t ghcr.io/example-org/shop-api:"$VERSION" \
  -t ghcr.io/example-org/shop-api:latest .
```

Always push the specific tag alongside `latest`. Deploying `latest` is fine;
being *unable* to deploy anything else is what makes a rollback impossible.

---

## Summary

| | Manifest | Source of truth | Into the artifact | Visible at |
| --- | --- | --- | --- | --- |
| Go library | — (none exists) | git tag `v1.4.0`, `/v2` path from v2 | n/a | consumer's `go.mod` |
| Go app | — | git tag | `-ldflags -X` | `GET /version` |
| React SPA | `package.json` (mirror) | git tag | Vite `define` | footer + `/version.json` |
| Next.js | `package.json` (mirror) | git tag | `env` + `generateBuildId` | footer |
| Docker image | — | git tag | build args → OCI labels | image tag |

Three failure modes this layout is designed to prevent:

- **A number nobody updated.** If a human can edit it, it will drift. Derive
  everything from the tag.
- **A running system that cannot say what it is.** Debugging a production
  issue without knowing the build is guesswork.
- **A version that exists in CI but nowhere else.** If the tag is not
  reachable from the running process, it was bookkeeping, not versioning.
