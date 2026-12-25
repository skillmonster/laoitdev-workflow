# Scaffold task blocks

Read this at step 3 of `project-scaffold`. Copy the blocks of the empty roles into `plan-scaffold.md`, then fill every `<...>`: absolute skill paths from the lookup, the repo path from `repos:`, the framework and architecture references of Q1 (`<framework>` is `fiber-v3` or `echo-v5`, `<http>` is `http-fiber` or `http-echo` to match), the `backend-auth` reference of Q3, the theme skill of Q5 and its references. Frontend: copy only the section of Q9, "Frontend role (TanStack Start)" or "Frontend role (Next.js)"; never mix them. The fields are those of `plan-be` (backend) and `plan-fe` (frontend) task blocks; keep them all so `review-standards plan` and the agents read them as usual. `inputs:` is `00-brief.md` for every task.

In BE-2 write out only the `files:` list of the chosen architecture, after the shared list, and drop the two labels.

Order: BE-1, BE-2, then FE-1 to FE-4 (FE-4 needs BE-2 for its real request). Only BE-1 and FE-1 may run in parallel.

## Backend role

```markdown
- task: BE-1. Scaffold: module, config, logger, database, errors, utils, middleware, app, /health, first migration
  agent: backend
  skills: <backend-standard>, <backend-logging>, <structured-logging>, <backend-mysql | backend-postgres>
  references: <backend-standard/references/fiber-v3.md | echo-v5.md>, <backend-standard/references/arch-clean.md | arch-package.md>, <backend-standard/references/response-classic.md | response-coded.md>, <backend-standard/references/bootstrap.md> (package on Postgres also <backend-postgres/references/arch-package.md>)
  files: <repo>/go.mod, <repo>/go.sum (every other file comes from `bash <plugin-root>/tools/scaffold-be.sh <repo> <module path> <fiber-v3|echo-v5> <mysql|postgres> <classic|coded>`, run first; it copies every starter, replaces {module} and prints the go mod init + go get line to run next)
  touch: none
  read-also: none (the starters are the reference)
  reuse: use the starters as copied; none other
  inputs: 00-brief.md
  tests: none: starter files copied unchanged; /health proves the wiring
  review: no
  probe: yes (the app runs once against a database for its log lines)
  done-when: verify passes (go build ./... && go vet ./... && go test ./...); tests: none added, the starter's own pass; bash <plugin-root>/tools/check-framework.sh <repo> and python3 <plugin-root>/tools/check-response.py <repo> <classic|coded> pass; go run golang.org/x/vuln/cmd/govulncheck@latest ./... run (a finding is an Open questions line, never an upgrade); APP_ENV=dev go run ./cmd/api (local, the default, prints plain text instead of JSON) started and stopped inside the task with GET /health -> 200; one request line and one error line (a 401 from the Auth stub counts) pass the structured-logging checklist (request_id, err object, service, env, ISO time); graceful shutdown and the starter's HTTP and DB timeouts kept; Open questions lists "middleware.Auth is a stub until BE-2"
```

```markdown
- task: BE-2. Auth: replace the stub with the <HS256 JWT | session token | OIDC> model, roles <Q4>
  agent: backend
  skills: <backend-standard>, <backend-auth>, <backend-error-validation>, <backend-request-response>, <backend-mysql | backend-postgres>
  references: <backend-standard/references/fiber-v3.md | echo-v5.md>, <backend-standard/references/arch-clean.md | arch-package.md>, <backend-standard/references/response-classic.md | response-coded.md>, <backend-auth/references/<model>.md>, <backend-auth/references/users-migration.md>, <backend-auth/references/<http>/shared.md>, <backend-auth/references/<http>/<model>.md> (<model> is jwt-hs256, session-db or oidc-jwks; only the one the model picks; on Postgres also <backend-auth/references/postgres.md>; for package also <backend-auth/references/arch-package.md>, and on Postgres <backend-postgres/references/arch-package.md>)
  files: <the files of both lists that the model has; OIDC has no login_limit.go>
    both architectures: <repo>/go.mod, <repo>/go.sum, <repo>/migrations/002_users.sql, <repo>/internal/utils/auth_context.go, <repo>/internal/utils/<token helpers of the reference>, <repo>/internal/middleware/auth.go, <repo>/internal/middleware/roles.go, <repo>/internal/middleware/login_limit.go, <repo>/internal/config/config.go, <repo>/cmd/api/main.go
    clean: <repo>/internal/models/auth.go, <repo>/internal/repository/user_repository.go, <repo>/internal/service/auth_service.go, <repo>/internal/handlers/auth_handler.go, <repo>/internal/routes.go, <repo>/internal/handlers/auth_server_test.go, <repo>/internal/handlers/auth_handler_test.go, <repo>/internal/repository/user_repository_integration_test.go (new folders internal/models, internal/repository, internal/service, internal/handlers: layout of arch-clean.md)
    package: <repo>/internal/auth/auth.go, <repo>/internal/auth/service.go, <repo>/internal/auth/sql.go, <repo>/internal/server/server.go, <repo>/internal/server/auth.go, <repo>/internal/server/auth_server_test.go, <repo>/internal/server/auth_test.go, <repo>/internal/auth/service_integration_test.go (new folders internal/auth, internal/server: layout of arch-package.md)
  touch: internal/middleware/auth.go: whole file: replaces the stub; go.mod: new: <golang.org/x/crypto and the modules the model's reference names>; internal/config/config.go: `Config`, `Load`; cmd/api/main.go: `main`
  read-also: <repo>/internal/utils/context.go, <repo>/internal/utils/errors.go, <repo>/internal/errors/errors.go (coded: also <repo>/internal/errors/codes.go)
  reuse: use GetUserIDAsInt (utils/context.go); use the errors of internal/errors (classic: Unauthorized, Forbidden, TooManyRequests; coded: Unauthenticated, InvalidCredentials, NoAccount, Forbidden, TooManyLogins, through the table of response-coded.md); none other
  inputs: 00-brief.md
  tests: <the auth test file above>: the eight checks of backend-auth section 6 (the reference's test file); <the integration test above>: the SQL against the real engine, an inactive account included
  review: yes (security)
  probe: yes (migration)
  done-when: verify passes with those tests; the integration test passes on a throwaway database with 001 and 002 applied; curl GET /api/v1/auth/profile without a token -> 401 {message, code}; the login limiter answers 429 on the 11th attempt in a minute (a test); the Standards check items of backend-auth section 7 pass (no contract exists yet, so its last item is n/a); bash <plugin-root>/tools/check-raw-sql.sh <repo> prints OK; with a seeded user, whose password the agent sets in its own throwaway database only, login -> 200 with session.token, else "not checked: no user"
```

## Frontend role (TanStack Start)

Start is a BFF like Next.js: no axios, no browser HTTP client, no token in `localStorage`. The token lives in an httpOnly cookie set by the login server function; the browser never calls the Go API, so there is no dev proxy and no `VITE_API_BASE_URL`. TanStack Query is installed only when Q10 is on. The rules and the checked code are in `start-standard` and `start-server-functions`; the scaffold command and the generated files were checked on `@tanstack/react-start` 1.170.1. FE-2 and FE-4 add middleware and authentication, so they carry `review: yes` (`review-standards plan` check 2b) and list `start-server-functions`.

```markdown
- task: FE-1. Scaffold and tooling
  agent: frontend
  skills: <frontend-standard>, <start-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>
  references: <start-standard/references/setup.md>
  files: <repo>/package.json, <repo>/bun.lock, <repo>/vite.config.ts, <repo>/tsconfig.json, <repo>/eslint.config.js, <repo>/vitest.config.ts, <repo>/src/router.tsx, <repo>/src/routes/__root.tsx, <repo>/src/routes/index.tsx, <repo>/src/styles.css (every other file the starter generates, such as tsr.config.json, prettier.config.js and .gitignore, is used as given)
  touch: package.json: scripts typecheck (tsc --noEmit) and test (vitest run --passWithNoTests) added to the starter's dev, build, lint; dependencies the listed skills name (zod, i18next, react-i18next, pino, @tanstack/react-form, the UI library of Q5; with Q10 on also @tanstack/react-query and @tanstack/react-router-ssr-query); devDependencies: +vitest, +jsdom, +@testing-library/react (approved with this plan; agents add no other dependency); every other file: whole file from `bunx @tanstack/cli@latest create <name> --framework React --build-tool vite --blank --no-install --no-git --no-intent --package-manager bun --toolchain eslint --non-interactive --target-dir <repo>` then `bun install` (the CLI sends anonymous telemetry unless TANSTACK_CLI_TELEMETRY_DISABLED=1); vitest.config.ts: jsdom, @vitejs/plugin-react, resolve.tsconfigPaths
  read-also: none
  reuse: use the Start starter as given; none other
  inputs: 00-brief.md
  tests: none: scaffold; vitest runs with passWithNoTests
  review: no
  done-when: bun run typecheck && bun run lint && bun run test && bun run build pass from <repo> (routeTree.gen.ts appears after the first build and is not edited); bun audit run (a finding is an Open questions line, never an upgrade); no screen of its own, so no Visual check
```

```markdown
- task: FE-2. Core: request middleware, server API client, session middleware, logging, i18n, theme, root route, design-system README
  agent: frontend
  skills: <frontend-standard>, <start-standard>, <start-server-functions>, <react-tanstack-router>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>, <structured-logging> (with Q10 on also <tanstack-query>)
  references: <start-standard/references/setup.md>, <start-standard/references/logging.md>, <start-server-functions/references/global-auth.md>, <start-standard/references/rendering.md>, <start-server-functions/references/auth-bff.md>, <start-server-functions/references/auth-<bearer | refresh | cookie-forward>.md>, <frontend-i18n/references/react-i18next.md>, <frontend-i18n/references/api-errors.md>, <theme skill setup reference: MUI references/start.md; shadcn references/dark-mode.md, the Start section>, <plugin-root>/skills/project-scaffold/references/ui-style.md
  files: <repo>/src/start.ts, <repo>/src/lib/logger.ts, <repo>/src/core/api/api-error.ts, <repo>/src/shared/hooks/useErrorText.ts, <repo>/src/core/api/server-api.ts, <repo>/src/core/api/transport.server.ts, <repo>/src/core/api/transports/types.ts, <repo>/src/core/api/transports/<bearer | refresh | cookie-forward>.server.ts (only the file of the `auth transport:` line), <repo>/src/core/server/global-auth.ts, <repo>/src/core/server/api-for.server.ts, <repo>/src/core/server/api-errors.ts, <repo>/src/core/auth/permissions.ts, <repo>/src/core/server/lang.functions.ts, <repo>/src/core/i18n/provider.tsx, <repo>/src/core/i18n/resources.ts, <repo>/src/core/i18n/locales/<lang>.json (one per language of Q6), <repo>/src/core/theme/<theme.ts (MUI) | provider.tsx (shadcn)>, <repo>/src/router.tsx, <repo>/src/routes/__root.tsx, <repo>/src/styles.css, <workspace>/docs/design-system/README.md
  touch: start.ts: functionMiddleware = [globalAuth] and requestMiddleware = createCsrfMiddleware (filter: serverFn) first, then the request logger of logging.md (x-request-id reused or minted and echoed, one JSON line per page request, child logger in context, a skip list for /health and /favicon.ico); logger.ts: Pino with the structured-logging field names and redaction; server-api: `send` (API_BASE_URL read per call, the /api/v1 prefix once, x-request-id forwarded) and `parse` (a non-2xx becomes an `ApiError` that carries the `AppError` of api-errors.md and never the raw body); api-error.ts and useErrorText.ts: whole file from api-errors.md (the same on both response standards); on `Response: external` also api-external.ts and its test from the samples (api-external.md, added to `references:` and `files:`), with `asHttpError` when the API answers 200 with an error, with the keys `errors.http.*`, `errors.field.*` and `errors.unknown` in every language and, on coded, `common.errors.4010001`, `4030001` and `4290001`; transport files: the interface and the one transport of the `auth transport:` line, as in the matching `auth-<bearer | refresh | cookie-forward>.md`, selected by AUTH_TRANSPORT in .env.example (cookie-forward also GO_COOKIES); global-auth.ts: a function whose file is outside PUBLIC_DIRS (default src/features/auth/server/) and has no session (`transport().hasSession()`) throws Unauthorized (fail-closed, no `.middleware()` per function); api-for.server.ts: `apiFor(requestId)` calls `transport().request` in a `*.server.ts` file; permissions.ts: Me type, `can`, `requirePermission` (redirect to /forbidden), client-safe; api-errors.ts: `failApi(e, { onForbidden })` for a read and `failForm(e)` for a write (it returns the error as data) (401 -> delete the cookie and redirect to /login, 403 -> a page's data call redirects to /forbidden, otherwise a code; never a raw message); lang.functions: getLang reads the `lang` cookie; i18n: one i18next instance per request (rendering.md), resources bundled, languages of Q6; root route: shellComponent with html, HeadContent, Scripts and the theme script (shadcn) or InitColorSchemeScript (MUI), component with the i18n provider and Outlet; router.tsx: getRouter (with Q10 on, the QueryClient created inside it and setupRouterSsrQueryIntegration); theme: built from the UI style line (palette tone, radius, elevation, density, dark mode toggle only when yes, motion level) as the row of ui-style.md says; design-system README: the rules of ui-style.md section 3, about 30 lines, no component code; no browser HTTP client
  read-also: none
  reuse: use the code shapes of start-standard references (setup.md start.ts, logging.md, rendering.md), of api-errors.md, and of auth-bff.md (transport, apiFor, failApi, failForm) and global-auth.md (globalAuth); none other
  inputs: 00-brief.md
  tests: <repo>/src/core/api/api-error.test.ts (the tests of api-errors.md), <repo>/src/core/api/server-api.test.ts (Authorization and x-request-id forwarded; a 4xx carries the Go code, sentence and fields, a 5xx no sentence), <repo>/src/core/i18n/provider.test.tsx (the language given is rendered; two providers with different languages do not affect each other)
  review: yes (CSRF and authentication middleware)
  done-when: verify and bun run test pass; bun run build passes; the production build served the way `conventions:` records (start-standard references/deploy.md): GET / answers 200 with an x-request-id header, an inbound x-request-id is echoed, one JSON request line carries it, and no password, token or cookie value appears in any log line (grep); a request with `Cookie: lang=lo` renders the Lao text and with lang=en the English text; start.ts is read to confirm createCsrfMiddleware is registered before the logger; docs/design-system/README.md states the UI style line and every rule of ui-style.md section 3
```

```markdown
- task: FE-3. Shared: form building blocks, data table, dialog providers
  agent: frontend
  skills: <frontend-standard>, <start-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <tanstack-form>, <zod-schema>
  references: <tanstack-form/references/bootstrap.md>, <tanstack-form/references/form-composition.md>, <tanstack-form/references/server-errors.md>, <theme skill table setup reference>
  files: <repo>/src/shared/components/form/<every App* field the bootstrap names>, <repo>/src/shared/components/form/server-errors.ts, <repo>/src/shared/components/form/index.ts, <repo>/src/shared/components/table/DataTable.tsx, <repo>/src/shared/components/table/TableSkeleton.tsx, <repo>/src/shared/components/EmptyState.tsx, <repo>/src/shared/providers/<snackbar, confirm dialog>.tsx, <repo>/src/routes/__root.tsx
  touch: form files: whole file from bootstrap.md and form-composition.md (every App* field, so feature tasks never add one); DataTable, TableSkeleton, EmptyState: new; __root.tsx: the snackbar and confirm providers mounted in the root route component (FE-2 wrote the file); no query provider (the SSR integration of FE-2 supplies the client when Q10 is on)
  read-also: <repo>/src/routes/__root.tsx, <repo>/src/core/theme/<theme.ts | provider.tsx>
  reuse: use useAppForm, withForm and the App* fields (tanstack-form bootstrap.md); use the DataTable wrapper of the theme skill; none other
  inputs: 00-brief.md
  tests: <repo>/src/shared/components/form/AppTextField.test.tsx (renders its label and shows an error)
  review: no
  done-when: verify, bun run test and bun run build pass; every App* field of bootstrap.md exists; no component reads localStorage, window or the clock while rendering (grep)
```

```markdown
- task: FE-4. Login screen, app shell and wiring
  agent: frontend
  skills: <frontend-standard>, <start-standard>, <start-server-functions>, <react-tanstack-router>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>, <tanstack-form>, <zod-schema>, <ui-audit> (with Q10 on also <tanstack-query>)
  references: <start-server-functions/references/auth-bff.md>, <start-server-functions/references/auth-<bearer | refresh | cookie-forward>.md>, <start-server-functions/references/probes.md>, <plugin-root>/skills/project-scaffold/references/ui-style.md, <workspace>/docs/design-system/README.md
  files: <repo>/src/features/auth/schemas/auth.schema.ts, <repo>/src/features/auth/server/auth.functions.ts, <repo>/src/features/auth/components/LoginForm.tsx, <repo>/src/routes/login.tsx, <repo>/src/routes/_layout.tsx, <repo>/src/routes/_layout/index.tsx, <repo>/src/routes/_layout/forbidden.tsx, <repo>/.env.example
  touch: auth.functions: loginFn (POST, .validator, `transport().login`, which sets the httpOnly cookies of the transport; returns { ok } and never a token), logoutFn (POST, `transport().logout`), getMeFn (in the public auth folder; returns `{ me }` with roles and permissions from the Go API, never null; Cache-Control private no-store; GET auth/me); _layout: beforeLoad asks getMeFn, throws redirect to /login and returns `{ me }` in the route context; forbidden.tsx: a plain "No access" page (the redirect search param accepts only a path that starts with a single /), nav, sign-out, empty home; login route: validateSearch for redirect, no guard; LoginForm: useAppForm with the schema of auth.schema.ts, submit through useServerFn(loginFn) (inside useMutation when Q10 is on), fields disabled until hydrated, router.invalidate() after success, field errors from the 422, one message for a 401; .env.example: API_BASE_URL with the /api/v1 prefix (server-only, no VITE_ prefix), LOG_LEVEL, APP_ENV, AUTH_TRANSPORT (and GO_COOKIES for cookie-forward)
  read-also: <repo>/src/start.ts, <repo>/src/core/api/server-api.ts, <repo>/src/core/server/global-auth.ts, <repo>/src/core/auth/permissions.ts, <repo>/src/shared/components/form/index.ts
  reuse: use useAppForm and App* fields (FE-3); use `transport()`, `apiFor`, globalAuth and requirePermission (FE-2); none other
  inputs: 00-brief.md
  tests: <repo>/src/features/auth/components/LoginForm.test.tsx (empty fields shown as errors; a wrong password shows the text of its code; a 422 shows its text under the field; success calls router.invalidate), <repo>/src/features/auth/redirect.test.ts (a path starting with a single / is kept; //host, https://host and a missing value become /)
  review: yes (login, session, CSRF)
  done-when: verify, bun run test and bun run build pass; on the production build, served the way `conventions:` records, the probes P1 to P5 and P7 of start-server-functions references/probes.md are run and each result (command, status, first line of the body) is under Verification: a protected function without the cookie returns the Unauthorized error and no data, a forged cross-origin POST and a POST without Origin get 403, a same-origin login works, and GET of a protected page without the cookie answers 307 to /login with Cache-Control private, no-store; Visual check of 04-fe-done.md for the login screen and shell, compared with the UI style line and docs/design-system/README.md (density, radius, one accent, dark mode present only when yes); one real request: when repos has a backend role, start it (go run ./cmd/api, stopped before the task ends) and log in from the screen with a seeded user -> the shell shows the profile; otherwise "not checked: <reason>" in the done file; with Q7 (no backend role here) the request goes to the given base URL, or "not checked"
```

## Frontend role (Next.js)

On Next.js: no axios, no router config, no `localStorage`, no TanStack Query (`nextjs-standard` Strategy A), and a Server Action for every mutation. The token lives in an httpOnly cookie set by the login action; the browser never calls the API, so there is no dev proxy and no `NEXT_PUBLIC_` variable. `proxy.ts` is the Next.js 16 name of `middleware.ts`: FE-2 uses the name of the installed major and records it under `Version gaps`.

```markdown
- task: FE-1. Scaffold and tooling
  agent: frontend
  skills: <frontend-standard>, <nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>
  references: none
  files: <repo>/package.json, <repo>/bun.lock, <repo>/next.config.ts, <repo>/tsconfig.json, <repo>/eslint.config.mjs, <repo>/vitest.config.ts, <repo>/src/app/layout.tsx, <repo>/src/app/page.tsx, <repo>/src/app/globals.css (every other file the starter generates, such as next-env.d.ts and public/, is used as given)
  touch: package.json: scripts dev, build, start, typecheck (tsc --noEmit), lint, test (vitest run --passWithNoTests); dependencies the listed skills name (ky, server-only, next-safe-action, zod, next-intl, pino, the UI library of Q5); devDependencies: +vitest, +jsdom, +@testing-library/react, +@vitejs/plugin-react, +pino-pretty (approved with this plan; agents add no other dependency); next.config.ts: serverExternalPackages ['pino', 'pino-pretty'] (structured-logging); every other file: whole file from `bun create next-app . --typescript --app --eslint --src-dir --import-alias "@/*" --use-bun --no-agents-md --disable-git` with `--tailwind` for shadcn or `--no-tailwind` for MUI (no AGENTS.md and no nested git repo; flags as the installed create-next-app accepts them, checked against 16.4); vitest.config.ts: jsdom, resolve.alias "@" -> src
  read-also: none
  reuse: use the create-next-app starter as given; none other
  inputs: 00-brief.md
  tests: none: scaffold; vitest runs with passWithNoTests
  review: no
  done-when: bun run typecheck && bun run lint && bun run test && bun run build pass from <repo>; bun audit run (a finding is an Open questions line, never an upgrade); no screen of its own, so no Visual check
```

```markdown
- task: FE-2. Core: server HTTP client, action client, session cookie, request guard, logging, i18n, theme, design-system README
  agent: frontend
  skills: <frontend-standard>, <nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>, <nextjs-server-actions>, <structured-logging>
  references: <nextjs-server-actions/references/action-client.md>, <frontend-i18n/references/next-intl.md>, <frontend-i18n/references/api-errors.md>, <structured-logging/references/typescript.md>, <theme skill setup reference: shadcn references/dark-mode.md; MUI the Providers section of nextjs-standard>, <plugin-root>/skills/project-scaffold/references/ui-style.md
  files: <repo>/src/core/api/api-error.ts, <repo>/src/shared/hooks/useErrorText.ts, <repo>/src/shared/utils/action-errors.ts, <repo>/src/core/api/server-ky.ts, <repo>/src/core/api/server-token.ts, <repo>/src/core/safe-action.ts, <repo>/src/shared/constants/index.ts, <repo>/src/lib/logger.ts, <repo>/src/lib/log-context.ts, <repo>/src/proxy.ts (middleware.ts below Next 16), <repo>/src/app/session-expired/route.ts, <repo>/src/i18n/request.ts, <repo>/messages/<lang>.json (one per language of Q6), <repo>/src/core/providers.tsx, <repo>/src/core/theme/theme.ts (MUI only), <repo>/src/app/layout.tsx, <repo>/src/app/globals.css, <workspace>/docs/design-system/README.md
  touch: server-ky: serverKy and withAuth from action-client.md section 2 (prefix API_BASE_URL with the /api/v1 prefix, no leading slash in paths; `prefixUrl` on ky 1), its hooks forward x-request-id; server-token: reads the cookie STORAGE_KEYS.ACCESS_TOKEN; safe-action: actionClient and authAction as in the reference; action-errors: toFieldErrors of section 3; api-error.ts and useErrorText.ts: whole file from api-errors.md (the same on both response standards); on `Response: external` also api-external.ts and its test from the samples (api-external.md, added to `references:` and `files:`), with `asHttpError` when the API answers 200 with an error, with the keys `errors.http.*`, `errors.field.*` and `errors.unknown` in every language and, on coded, `common.errors.4010001`, `4030001` and `4290001`; proxy: mints or reuses x-request-id, a request without the cookie on a non-public path -> /login, with the cookie on /login -> / (edge runtime: no Pino, no token check); session-expired route: deletes the cookie and redirects to /login (a Server Component cannot delete a cookie, and a stale cookie on /login would loop with the proxy); i18n: languages of Q6 without locale in the URL, locale from the NEXT_LOCALE cookie; layout.tsx: whole file per the Providers section of nextjs-standard; theme: built from the UI style line (palette tone, radius, elevation, density, dark mode toggle only when yes, motion level) as the row of ui-style.md says (MUI in theme.ts with AppRouterCacheProvider, shadcn as tokens in globals.css with next-themes); design-system README: the rules of ui-style.md section 3, about 30 lines, no component code; no browser HTTP client and no QueryClient
  read-also: none
  reuse: use actionClient, authAction, serverKy, withAuth, getServerToken and toFieldErrors (action-client.md); use toAppError and errorText (api-errors.md); use getLogger (structured-logging typescript.md); none other
  inputs: 00-brief.md
  tests: <repo>/src/proxy.test.ts (no cookie -> /login; cookie on /login -> /; a static path passes; x-request-id minted when missing and kept when present), <repo>/src/core/api/api-error.test.ts (the tests of api-errors.md), <repo>/src/core/safe-action.test.ts (authAction without the cookie -> UNAUTHENTICATED; a ky HTTPError with the error body of the project's response standard reaches the client as an AppError with its code and sentence)
  review: no
  done-when: verify and bun run test pass; bun run build passes; no password or token in any log line (grep the logger calls); docs/design-system/README.md states the UI style line and every rule of ui-style.md section 3
```

```markdown
- task: FE-3. Shared: form building blocks, data table, dialog providers
  agent: frontend
  skills: <frontend-standard>, <nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <tanstack-form>, <zod-schema>
  references: <tanstack-form/references/bootstrap.md>, <tanstack-form/references/form-composition.md>, <tanstack-form/references/server-errors.md>, <theme skill table setup reference>
  files: <repo>/src/shared/components/form/<every App* field the bootstrap names>, <repo>/src/shared/components/form/server-errors.ts, <repo>/src/shared/components/form/index.ts, <repo>/src/shared/components/table/DataTable.tsx, <repo>/src/shared/components/table/TableSkeleton.tsx, <repo>/src/shared/components/EmptyState.tsx, <repo>/src/shared/providers/<snackbar, confirm dialog>.tsx, <repo>/src/core/providers.tsx
  touch: form files: whole file from bootstrap.md and form-composition.md (every App* field, so feature tasks never add one), each file that uses a hook or an interactive component of the UI library starts with 'use client'; DataTable, TableSkeleton, EmptyState: new; core/providers.tsx: adds the snackbar and confirm providers (FE-2 wrote the file); no query provider
  read-also: <repo>/src/core/providers.tsx, <repo>/src/core/theme/theme.ts (MUI) or <repo>/src/app/globals.css (shadcn)
  reuse: use useAppForm, withForm and the App* fields (tanstack-form bootstrap.md); use the DataTable wrapper of the theme skill; none other
  inputs: 00-brief.md
  tests: <repo>/src/shared/components/form/AppTextField.test.tsx (renders its label and shows an error)
  review: no
  done-when: verify, bun run test and bun run build pass; every App* field of bootstrap.md exists; no file without a hook or interactivity carries 'use client'
```

```markdown
- task: FE-4. Login screen, app shell and wiring
  agent: frontend
  skills: <frontend-standard>, <nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>, <nextjs-server-actions>, <tanstack-form>, <zod-schema>, <ui-audit>
  references: <nextjs-server-actions/references/hooks-and-forms.md>, <plugin-root>/skills/project-scaffold/references/ui-style.md, <workspace>/docs/design-system/README.md
  files: <repo>/src/features/auth/schemas/auth.schema.ts, <repo>/src/features/auth/services/auth.service.ts, <repo>/src/features/auth/actions/login.action.ts, <repo>/src/features/auth/actions/logout.action.ts, <repo>/src/features/auth/components/LoginForm.tsx, <repo>/src/app/login/page.tsx, <repo>/src/app/(app)/layout.tsx, <repo>/src/app/(app)/page.tsx, <repo>/.env.example
  touch: login.action: POST auth/login through serverKy, then sets the cookie STORAGE_KEYS.ACCESS_TOKEN (httpOnly, sameSite lax, secure only in production, maxAge from session.expires_at) and never returns the token to the browser; logout.action: deletes the cookie and redirects to /login; auth.service: login and profile (server-only); (app)/layout: loads the profile with the cookie token, a 401 redirects to /session-expired, shows nav and sign-out; (app)/page: empty home; LoginForm: useAppForm with the schema of auth.schema.ts, submit through the action (hooks-and-forms.md section 2), field errors from the 422, one message for a 401; .env.example: API_BASE_URL with the /api/v1 prefix (server-only, no NEXT_PUBLIC_)
  read-also: <repo>/src/core/safe-action.ts, <repo>/src/core/api/server-ky.ts, <repo>/src/core/api/server-token.ts, <repo>/src/shared/components/form/index.ts
  reuse: use useAppForm and App* fields (FE-3); use actionClient, serverKy and withAuth (FE-2); none other
  inputs: 00-brief.md
  tests: <repo>/src/features/auth/actions/login.action.test.ts (success sets an httpOnly cookie and the returned data holds no token; 401 -> the Go code with status 401; 422 -> field errors), <repo>/src/features/auth/components/LoginForm.test.tsx (empty fields shown as errors; a wrong password shows the text of its code; a 422 shows its text under the field)
  review: yes (login)
  done-when: verify, bun run test and bun run build pass; Visual check of 04-fe-done.md for the login screen and shell, compared with the UI style line and docs/design-system/README.md (density, radius, one accent, dark mode present only when yes); one real request: when repos has a backend role, start it (go run ./cmd/api, stopped before the task ends), GET /api/v1/auth/profile without a token -> 401, and a request to the app's / without the cookie -> redirect to /login; with a seeded user, log in from the screen -> the shell shows the profile; otherwise "not checked: <reason>" in the done file; with Q7 (no backend role here) the request goes to the given base URL, or "not checked"
```
