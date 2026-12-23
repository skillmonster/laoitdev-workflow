# Setup (TanStack Start)

Checked on `@tanstack/react-start` 1.170.1 (npm `latest` at the time), `@tanstack/react-router` 1.171.0, Vite 8.4, React 19.3, TypeScript 6.0, bun 1.3, Node 24.

## Scaffold

```bash
bunx @tanstack/cli@latest create <name> --framework React --build-tool vite --blank --no-install \
  --no-git --no-intent --package-manager bun --toolchain eslint --non-interactive --target-dir <path>
cd <path> && bun install
```

| Flag | Meaning |
|---|---|
| `--blank` | one route, no starter UI, no Tailwind, no tests |
| `--no-install`, `--no-git`, `--no-intent` | skip install, git init, and the coding-agent skill mapping |
| `--toolchain eslint\|biome`, `--no-toolchain` | linter choice (a project here uses eslint) |
| `--deployment <cloudflare\|netlify\|nitro\|railway\|render\|vercel>` | adds that adapter (`nitro` adds the beta `nitro` package, see `deploy.md`) |
| `--build-tool vite\|rsbuild` | bundler |
| `--router-only` | file-based routing **without** Start (a possible target for moving an old Vite SPA; not run) |
| `--add-ons`, `--template` | extras; do not use unless asked |

The CLI sends anonymous telemetry unless `TANSTACK_CLI_TELEMETRY_DISABLED=1`.

## What the blank scaffold contains

`.cta.json`, `.gitignore`, `.prettierignore`, `.vscode/settings.json`, `README.md`, `eslint.config.js`, `package.json`, `prettier.config.js`, `tsconfig.json`, `tsr.config.json`, `vite.config.ts`, `src/router.tsx`, `src/routes/__root.tsx`, `src/routes/index.tsx`, `src/styles.css`.

- Dependencies: `@tanstack/react-router`, `@tanstack/react-start`, `react`, `react-dom`. Dev: `vite`, `@vitejs/plugin-react`, `typescript`, `eslint`, `@tanstack/eslint-config`, `prettier`, `@types/*`.
- Scripts: `dev` (`vite dev --port 3000`), `generate-routes` (= `vite build`), `build`, `preview`, `lint`, `format`, `check`. **No `typecheck`, no `test`.**
- `vite dev` moves to the next free port when 3000 is taken; trust the port in its log.
- `routeTree.gen.ts` is created by the first `vite dev` or `vite build`.

## Files you will touch

```ts
// vite.config.ts
import { defineConfig } from 'vite'
import { tanstackStart } from '@tanstack/react-start/plugin/vite'
import viteReact from '@vitejs/plugin-react'

export default defineConfig({
  resolve: { tsconfigPaths: true },
  plugins: [tanstackStart(), viteReact()],
})
```

```tsx
// src/router.tsx
import { createRouter } from '@tanstack/react-router'
import { routeTree } from './routeTree.gen'

export function getRouter() {
  return createRouter({ routeTree, scrollRestoration: true, defaultPreload: 'intent', defaultPreloadStaleTime: 0 })
}

declare module '@tanstack/react-router' {
  interface Register { router: ReturnType<typeof getRouter> }
}
```

```ts
// src/start.ts: create it before the first server function; without CSRF it is unprotected
import { createCsrfMiddleware, createStart } from '@tanstack/react-start'

export const startInstance = createStart(() => ({
  requestMiddleware: [
    createCsrfMiddleware({ filter: (ctx) => ctx.handlerType === 'serverFn' }),
    // requestLogger goes here: see logging.md
  ],
}))
```

```tsx
// src/routes/__root.tsx
export const Route = createRootRoute({
  head: () => ({ meta: [{ charSet: 'utf-8' }, { name: 'viewport', content: 'width=device-width, initial-scale=1' }, { title: '...' }] }),
  component: RootComponent,      // providers that need route data (i18n), then <Outlet />
  shellComponent: RootDocument,  // <html>, <HeadContent />, <Scripts />, document-level providers and the theme script
})
```

`HeadContent` goes in `<head>` and `Scripts` at the end of `<body>`: forgetting either breaks the app. Never edit `routeTree.gen.ts`. Add the UI library from the matched theme skill.

`tsconfig.json` has `paths` for `#/*` and `@/*` (both `./src/*`). `package.json` has `"imports": { "#/*": "./src/*" }`. Use `@/` in code, like the other frontend skills.

## Scripts to add

```json
"typecheck": "tsc --noEmit",
"test": "vitest run --passWithNoTests"
```

`bun add -d vitest` first. A plan that adds them lists `package.json` under `touch:` and names the devDependency. The scaffold's ESLint config rejects `// @ts-nocheck` and reports `no-unnecessary-condition` where TypeScript cannot see a variable changed inside a callback; restructure the code instead of disabling the rule.

## Build tool notes

- Vite 8 or newer. `vite` and `@rsbuild/core` are optional peer dependencies of `@tanstack/react-start`.
- `ssr.noExternal: ['@mui/*']` appears in the official MUI example. A production build of MUI 7 worked without it *(checked)*; dev mode without it was not tried.
- A compile-time constant: `define: { __APP_VERSION__: JSON.stringify(version) }` in `vite.config.ts`, plus `declare const __APP_VERSION__: string`.
- One `bun add` at a time with the dev server stopped.
