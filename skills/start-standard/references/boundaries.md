# Server / client boundaries: Import Protection and execution helpers

Checked on `@tanstack/react-start` 1.170.1 with `vite build` and a browser.

## What Import Protection does

It is on by default. It checks every import under `src/`:

| Environment | Denied by default |
|---|---|
| client bundle | files `**/*.server.*`, and the specifier `@tanstack/react-start/server` |
| server bundle | files `**/*.client.*` |

In dev a violation only warns (the import becomes a mock). In `vite build` it **fails the build** *(checked)*. So a dev warning is a real bug to fix, not noise.

## The folder trap (checked)

Only the **file name** counts. A file `src/features/x/server/db.ts` holding a secret, imported by a component, **built without error and the secret was in the client bundle** *(checked)*. A `server/` folder gives no protection.

Rules:
- Server-only helpers (DB, secrets, Go API client with a key) are named `*.server.ts`, **or** start with `import '@tanstack/react-start/server-only'`. The marker was checked: the same file then fails the build.
- `*.functions.ts` files can live in `server/`. Do **not** add `'**/server/**'` to `importProtection.client.files`: it also denies the legitimate `*.functions.ts` that routes import, and the build fails *(checked)*.
- A client-only file (`localStorage`, `window`) is named `*.client.ts` or starts with `import '@tanstack/react-start/client-only'`. Importing it into a component that renders on the server fails the build; wrap the use in `<ClientOnly>` or load it in an effect.
- Type-only imports are ignored. A mixed import (`import { type A, b }`) is still checked.
- Never set `importProtection.enabled: false`. Never use `behavior: 'mock'` in build.

## Read a violation

The message has `Denied by`, `Importer`, `Resolved` and a numbered `Trace` from the route to the denied file. Step 1 is the entry. Fix the edge nearest the entry, not the denied file.

Common cause: a **mixed barrel** (`index.ts` re-exporting a safe function and a `*.server` one). Split it into two entry points. A helper placed in the same file as a `createServerFn` but used outside the handler keeps its server imports alive in the client build. Move it to a `*.server.ts` file or wrap it in `createServerOnlyFn`.

## Execution helpers

| Helper | Server | Browser |
|---|---|---|
| `createServerFn().handler` | runs | RPC call (public endpoint, see `start-server-functions`) |
| `createServerOnlyFn(fn)` | runs | **throws** `can only be called on the server` *(checked)* |
| `createClientOnlyFn(fn)` | throws | runs |
| `createIsomorphicFn().server(a).client(b)` | runs `a` | runs `b` |

- A loader runs on both sides. `createServerOnlyFn` inside a loader works on the first request and **throws on client navigation**. Use a server function in loaders.
- `createIsomorphicFn` used while rendering gives different text on the server and in the browser: **hydration error** *(checked: server `srv`, browser `cli`)*. Use it for logging or storage helpers, never for rendered values.
- `process.env.X` in a component or loader is not safe. Read secrets inside a server function or a `*.server.ts` file.
- The compiler removes server-only imports that only the handler used. If the same import is used elsewhere in the file it stays, and Import Protection reports it.
