# Scaffold task blocks

Read this at step 3 of `project-scaffold`. Copy the blocks of the empty roles into `plan-scaffold.md`, then fill every `<...>`: absolute skill paths from the lookup, the repo path from `repos:`, the Fiber reference of Q1, the `backend-auth` reference of Q3, the theme skill of Q5 and its references. The fields are those of `plan-be` (backend) and `plan-fe` (frontend) task blocks; keep them all so `review-standards plan` and the agents read them as usual. `inputs:` is `00-brief.md` for every task.

Order: BE-1, BE-2, then FE-1 to FE-4 (FE-4 needs BE-2 for its real request). Only BE-1 and FE-1 may run in parallel.

## Backend role

```markdown
- task: BE-1. Scaffold: module, config, logger, database, errors, utils, middleware, app, /health, first migration
  agent: backend
  skills: <backend-standard>, <backend-logging>, <structured-logging>, <backend-mysql | backend-postgres>
  references: <backend-standard/references/v2.md | v3.md>, <backend-standard/references/bootstrap.md>
  files: <repo>/go.mod, <repo>/go.sum (every other file comes from `bash <plugin-root>/tools/scaffold-be.sh <repo> <module path> <v2|v3> <mysql|postgres>`, run first; it copies every starter, replaces {module} and prints the go mod init + go get line to run next)
  touch: config.go: the env the app needs beyond the starter (none by default)
  read-also: none (the starters are the reference)
  reuse: use the starters as copied; none other
  inputs: 00-brief.md
  tests: none: starter files copied unchanged; /health proves the wiring
  review: no
  probe: yes (the app runs once against a database for its log lines)
  done-when: verify passes (go build ./... && go vet ./... && go test ./...); go run golang.org/x/vuln/cmd/govulncheck@latest ./... run (a finding is an Open questions line, never an upgrade); go run ./cmd/api started and stopped inside the task with GET /health -> 200; one request line and one error line (a 401 from the Auth stub counts) pass the structured-logging checklist (request_id, err object, service, env, ISO time); graceful shutdown and the starter's HTTP and DB timeouts kept; Open questions lists "middleware.Auth is a stub until BE-2"
```

```markdown
- task: BE-2. Auth: replace the stub with the <HS256 JWT | session token | OIDC> model, roles <Q4>
  agent: backend
  skills: <backend-standard>, <backend-auth>, <backend-error-validation>, <backend-request-response>, <backend-mysql | backend-postgres>
  references: <backend-standard/references/v2.md | v3.md>, <backend-auth/references/jwt-hs256.md | session-db.md | oidc-jwks.md> (only the one the model picks)
  files: <repo>/internal/models/auth.go, <repo>/internal/utils/auth_context.go, <repo>/internal/utils/<token helpers of the reference>, <repo>/internal/middleware/auth.go, <repo>/internal/middleware/roles.go, <repo>/internal/middleware/login_limit.go, <repo>/internal/repository/auth_repository.go, <repo>/internal/service/auth_service.go, <repo>/internal/handler/auth_handler.go, <repo>/internal/routes.go, <repo>/internal/config/config.go, <repo>/cmd/api/main.go, <repo>/migrations/002_users.sql, <repo>/internal/handler/auth_handler_test.go
  touch: auth.go (middleware): stub replaced by the reference's Auth; 002_users.sql: users from models.Account (id, username unique, password_hash, role, active, timestamps); session model adds the sessions table of the reference; OIDC adds subject; a seed only when Q3 settled who creates the first user
  read-also: <repo>/internal/utils/context.go, <repo>/internal/utils/errors.go, <repo>/internal/errors/errors.go
  reuse: use GetUserIDAsInt (utils/context.go); use Unauthorized, Forbidden, TooManyRequests (internal/errors); none other
  inputs: 00-brief.md
  tests: <repo>/internal/handler/auth_handler_test.go: the eight checks of backend-auth section 6 (the reference's test file)
  review: yes (security)
  probe: no
  done-when: verify passes with those tests; curl GET /api/v1/auth/profile without a token -> 401 {message, code}; the login limiter answers 429 on the 11th attempt in a minute (a test); the Standards check items of backend-auth section 7 pass; with a seeded user login -> 200 with session.token, else "not checked: no user"
```

## Frontend role

```markdown
- task: FE-1. Scaffold and tooling
  agent: frontend
  skills: <frontend-standard>, <react-standard | nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>
  references: none
  files: <repo>/package.json, <repo>/bun.lock, <repo>/vite.config.ts, <repo>/tsconfig.json, <repo>/tsconfig.app.json, <repo>/tsconfig.node.json, <repo>/eslint.config.js, <repo>/index.html, <repo>/src/main.tsx, <repo>/src/App.tsx, <repo>/src/vite-env.d.ts
  touch: package.json: scripts dev, build, typecheck, lint, test; dependencies the listed skills name; devDependencies: +vitest, +jsdom, +@testing-library/react (approved with this plan; agents add no other dependency); others: whole file from bun create vite
  read-also: none
  reuse: use the Vite starter as given; none other
  inputs: 00-brief.md
  tests: none: scaffold; vitest runs with passWithNoTests
  review: no
  done-when: bun run typecheck && bun run lint && bun run test pass from <repo>; bun audit run (a finding is an Open questions line, never an upgrade); no screen, so no Visual check
```

```markdown
- task: FE-2. Core: HTTP client, query client, router, root route, auth guard, theme, i18n, design-system README
  agent: frontend
  skills: <frontend-standard>, <react-standard | nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>
  references: <react-standard/references/core-infrastructure.md>, <react-standard/references/storage-store.md>, <theme skill setup reference>, <plugin-root>/skills/project-scaffold/references/ui-style.md
  files: <repo>/src/core/api/axios.config.ts, <repo>/src/core/api/query-client.config.ts, <repo>/src/core/api/index.ts, <repo>/src/core/router/router.config.tsx, <repo>/src/core/router/router.context.ts, <repo>/src/core/auth/session-storage.ts, <repo>/src/core/auth/auth-guard.ts, <repo>/src/routes/__root.tsx, <repo>/src/core/theme/theme.ts, <repo>/src/core/i18n/i18n.config.ts, <repo>/src/core/i18n/locales/<lang>.json (one per language of Q6), <workspace>/docs/design-system/README.md
  touch: axios: Bearer from session storage, 401 clears the session and redirects to /login; i18n: languages of Q6; theme: built from the UI style line (palette tone, radius, elevation, density, dark mode toggle only when yes, motion level) as the row of ui-style.md says; design-system README: the rules of ui-style.md section 3, about 30 lines, no component code
  read-also: none
  reuse: use axiosInstance and queryClient shape (core-infrastructure.md); use storageCache and STORAGE_KEYS (storage-store.md); none other
  inputs: 00-brief.md
  tests: <repo>/src/core/auth/auth-guard.test.ts (no session -> /login; a 401 clears the session; a signed-in user on /login -> home)
  review: no
  done-when: verify and bun run test pass; bun run build passes (the root route now exists); routeTree.gen.ts is generated, not edited; docs/design-system/README.md states the UI style line and every rule of ui-style.md section 3
```

```markdown
- task: FE-3. Shared: providers, form building blocks, data table
  agent: frontend
  skills: <frontend-standard>, <react-standard | nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <tanstack-form>, <zod-schema>
  references: <tanstack-form/references/bootstrap.md>, <tanstack-form/references/form-composition.md>, <theme skill table setup reference>
  files: <repo>/src/shared/components/form/<every App* field the bootstrap names>, <repo>/src/shared/components/form/index.ts, <repo>/src/shared/components/table/DataTable.tsx, <repo>/src/shared/components/table/TableSkeleton.tsx, <repo>/src/shared/components/EmptyState.tsx, <repo>/src/shared/providers/<snackbar, confirm dialog, query, theme, i18n>.tsx, <repo>/src/shared/providers/index.tsx
  touch: form files: whole file from bootstrap.md and form-composition.md (every App* field, so feature tasks never add one); DataTable, TableSkeleton, EmptyState: new
  read-also: <repo>/src/core/theme/theme.ts
  reuse: use useAppForm, withForm and the App* fields (tanstack-form bootstrap.md); use the DataTable wrapper of the theme skill; none other
  inputs: 00-brief.md
  tests: <repo>/src/shared/components/form/AppTextField.test.tsx (renders its label and shows an error)
  review: no
  done-when: verify, bun run test and bun run build pass; every App* field of bootstrap.md exists
```

```markdown
- task: FE-4. Login screen, app shell and wiring
  agent: frontend
  skills: <frontend-standard>, <react-standard | nextjs-standard>, <frontend-theme-mui | frontend-theme-shadcn>, <feature-architecture>, <frontend-i18n>, <ui-audit>
  references: <plugin-root>/skills/project-scaffold/references/ui-style.md, <workspace>/docs/design-system/README.md
  files: <repo>/src/features/auth/api/auth.api.ts, <repo>/src/features/auth/hooks/useLogin.ts, <repo>/src/features/auth/components/LoginForm.tsx, <repo>/src/routes/login.tsx, <repo>/src/routes/_layout.tsx, <repo>/src/routes/_layout/index.tsx, <repo>/.env.example, <repo>/vite.config.ts
  touch: LoginForm: POST /api/v1/auth/login, session stored, profile loaded; _layout: nav, sign-out, empty home; .env.example: VITE_API_BASE_URL with the /api/v1 prefix; vite.config.ts: dev proxy to the backend
  read-also: <repo>/src/core/auth/session-storage.ts, <repo>/src/core/auth/auth-guard.ts, <repo>/src/shared/components/form/index.ts
  reuse: use useAppForm and App* fields (FE-3); use axiosInstance (FE-2); none other
  inputs: 00-brief.md
  tests: <repo>/src/features/auth/components/LoginForm.test.tsx (422 on empty fields shown; 401 message shown; success stores the session)
  review: yes (login)
  done-when: verify, bun run test and bun run build pass; Visual check of 04-fe-done.md for the login screen and shell, compared with the UI style line and docs/design-system/README.md (density, radius, one accent, dark mode present only when yes); one real request: when repos has a backend role, start it (go run ./cmd/api, stopped before the task ends) and call GET /api/v1/auth/profile through the dev proxy without a token -> 401 proves the path; with a seeded user, log in from the screen -> the shell shows the profile; otherwise "not checked: <reason>" in the done file; with Q7 (no backend role here) the request goes to the given base URL, or "not checked"
```
