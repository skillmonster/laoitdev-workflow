# Plan: two response standards, `classic` and `coded`

Status: approved and implemented on 2026-12-25, not committed. Test results: `docs/hosts.md`. The rules in force are in `backend-standard` `references/response-coded.md`; this file is the history.

Changed while building: the checker is Python (`check-response.py`); one client helper reads both standards, so the frontend has no second copy; field texts use `errors.field.<tag>`; `FlatSuccessCreated` and `FlatSuccessArray` do not exist on `coded`, where the code sets the status.

Added afterwards: `Response: external`, for a frontend or mobile app whose API somebody else designed (`frontend-i18n` `references/api-external.md`).

## Goal

Add a second response standard with a 7-digit `code` paired with a fixed `message`. Projects on today's standard keep working with no edit. A project picks one, as it does with `Architecture:`.

## Old and new

| | `classic` (today, stays the default) | `coded` (new) |
|---|---|---|
| Error `code` | 8 general words: `CONFLICT` | 7 digits as a string: `"4090101"` |
| Error `message` | A sentence: `user with this email already exists` | A fixed name: `USER_EMAIL_ALREADY_EXISTS` |
| Success body | `message` + entity | `code` + `message` + entity |
| Validation `errors[]` | `field`, `tag`, `message` | The same |
| `detail` | None | A sentence that explains the answer, on every answer |
| HTTP status | 400, 401, 403, 404, 409, 422, 429, 500 | The same |
| Which rule failed | Read the sentence | Read the code |
| Text the user sees | `message`, or a translation by `code` | A translation by `code`; without one, `detail` |
| Go call | `apperr.EntityExists("user", "email")` | `apperr.New(apperr.UserEmailAlreadyExists)` |
| Where codes live | Constants in `internal/errors/errors.go` | The registry, `internal/errors/codes.go` |

The same duplicate e-mail, both with HTTP 409:

```json
{ "code": "CONFLICT", "message": "user with this email already exists" }
```

```json
{ "code": "4090101", "message": "USER_EMAIL_ALREADY_EXISTS" }
```

## Rules of `coded`

`409` `01` `01` = HTTP status, module, case. Read it in this order:

1. Starts with `2`: success.
2. Starts with `422`: validation error. `errors[]` names the fields.
3. Ends with `00`: standard error. The HTTP status says it all.
4. Ends with `01` to `99`: business error.

- Module `00` is common: `4010000 UNAUTHORIZED`, `5000000 INTERNAL_ERROR`. Each project numbers its own modules from `01`, by business subject, not by table.
- One code has one message. The name is `MODULE_SUBJECT` in upper case; module `00` has no prefix. No values in the name (no `USER_12_NOT_FOUND`).
- The real HTTP status always equals the first 3 digits. The status is computed from the code, so the two cannot differ.
- A published code never changes its meaning and is never reused.
- A new business code is added only when the client must show or do something different.
- An unknown code shows `detail` with the code, never the raw `message`.

### `detail`: the sentence

```json
{
  "code": "4000301",
  "message": "SALE_INSUFFICIENT_STOCK",
  "detail": "Only 3 left, but 5 requested."
}
```

- Every answer has it, success included. It is one plain English sentence for a person.
- The registry holds the default sentence beside the code and the message: `register("4000301", "SALE_INSUFFICIENT_STOCK", "There is not enough stock.")`. A code without one is refused.
- When the sentence needs values: `apperr.New(apperr.SaleInsufficientStock).WithDetail("Only %d left, but %d requested.", stock, quantity)`.
- Only what this caller may see. Never `err.Error()`, SQL, a stack trace or another user's data. A 5xx always has the default sentence.
- A failed login has one fixed sentence: it must not tell which part was wrong.
- The client may show it, but never compares it: the wording may change at any time, the code may not.

### Cases of a success

| Code | Meaning | Name |
|---|---|---|
| `200xx00` | One item | `USER_RETRIEVED` |
| `200xx01` | A list | `USER_LIST_RETRIEVED` |
| `200xx02` | Updated | `USER_UPDATED` |
| `200xx03` | Deleted | `USER_DELETED` |
| `200xx04` and up | An action of the module | `SALE_CANCELLED` |
| `201xx00` | Created | `USER_CREATED` |

## How agents pick the standard

One line in `AGENTS.md`, like `Architecture:`:

```
Response: <classic | coded>   # optional; omit = read from the code
```

With no line: `internal/errors/codes.go` exists in the backend repo means `coded`; anything else means `classic`. A workspace with only a frontend or mobile repo has no backend to look at: `/project-profile` and `/project-scaffold` ask, and the line is then required for `coded`. An empty repo gets the answer to a `/project-scaffold` question, recommended `classic`. So existing projects need no edit.

| Who | What it does with the line |
|---|---|
| `/project-profile` | Detects it, shows the evidence, writes it after a yes |
| `/project-scaffold` | Asks for a new backend, passes it to `scaffold-be.sh` |
| `plan-contract`, `contract` agent | Reads `codes.go`, puts code and message of every response in the contract, proposes numbers for new ones |
| `plan-be`, `backend` agent | Reads only the reference of that standard, adds new codes to the registry |
| `plan-fe`, `plan-mobile` and their agents | Adds a translation in every language for each new code |
| `review-standards` code | Blocker when a change mixes the standards, reuses a code, or shows a raw `message` |

## Keeping the two apart

### Files

Nothing is copied over anything else. A file that differs lives in the folder of its standard, and the scaffold copies one folder only, as it does for the framework:

```
assets/common/                         both standards; holds no code and no sentence of either
assets/<framework>/                    both standards; the same rule
assets/response/classic/common/        internal/errors/errors.go
assets/response/classic/<framework>/   internal/utils/errors.go, response.go and their tests
assets/response/coded/common/          internal/errors/errors.go, codes.go, codes_test.go
assets/response/coded/<framework>/     internal/utils/errors.go, response.go and their tests
```

The skills follow the same split: `references/response-classic.md` and `references/response-coded.md`. An agent reads one of them, never both.

### Where they would mix today

| Leak found in the shared files | Fix |
|---|---|
| `echo-v5/internal/utils/errors_test.go` expects `classic` bodies | Moves to `response/classic/echo-v5/` |
| `validate.go` and the three `recover.go` call `NewInternalError("...")` | Call `apperr.Internal()`, which both standards define |
| The three starter `auth.go` call `Unauthorized("...")` with two sentences | Call `apperr.Unauthenticated()`, which both define |
| `validate.go`, `request.go`, `pagination.go` call `NewValidationError(fields...)` | Stays: same call and same `errors[]` in both, no code or sentence in it |
| Samples write a body by hand: delete (2) and logout (2) | Both standards get `utils.FlatSuccessMessage`; no sample writes a body by hand |

So shared files may use three constructors only: `Internal()`, `Unauthenticated()`, `NewValidationError(fields...)`.

### What stops a mix

Tried on 2026-12-25 with a prototype on Fiber v3, outside the repo:

| Mix | Stopped by | Tried |
|---|---|---|
| `EntityExists`, `Unauthorized("...")`, `NewInternalError("...")` in a `coded` project | Compiler: they do not exist there | yes |
| `FlatSuccessObject(c, "User created", ...)` in a `coded` project | Compiler: it wants a `Code`, not text | yes |
| `apperr.New("4090101")`, a number typed by hand | Compiler: only `codes.go` can make a `Code` | yes |
| `apperr.New(apperr.UserEmailExists)` in a `classic` project | Compiler: they do not exist there | yes |
| `classic` `utils/errors.go` left in a `coded` project | Compiler: its constants are gone | yes |
| Two codes with one number | `codes.go` panics in the first test | yes |
| `c.JSON(fiber.Map{"message": ...})`, `fiber.NewError(409, ...)` | **Not the compiler.** `tools/check-response.py` | yes |
| `Response:` says one standard and the code is the other | `tools/check-response.py` | yes |
| Frontend or Flutter translations of the other standard | `tools/check-response.py` | yes |

`tools/check-response.py <repo> [classic|coded]` is built like `check-framework.sh`:

- Go: names the standard it finds, fails when it is not the one in `AGENTS.md`, and fails on a body or framework error written by hand outside `internal/utils`. In a `classic` project that last check covers changed files only, so old code does not block a task.
- Frontend and mobile, `coded` only: under `common.errors` only 7-digit keys and `unknown`; no fallback to `error.message`; every code in every language.
- It runs in three places: the agent before it finishes, `review-standards` code (a hit is a Blocker), and `test-starters.sh`.

## Tasks

**1. Go starter**
- Split `assets/` as in "Files" above and fix the five leaks. `classic` first, with its tests still passing, then `coded`.
- `coded` adds `utils.ValidateAs(v, &req, code)`, which gives a 422 its module code; without it the answer is the common `4220000`.
- `tools/scaffold-be.sh`: optional fifth argument `classic|coded`, default `classic`. It copies `common`, the framework, and the two folders of that standard.
- New `tools/check-response.py` and `tools/test-check-response.py`, run by `check-plugin.sh`.

**2. Backend skills**
- `backend-standard/SKILL.md`: a "Response router" next to the other two.
- New `backend-standard/references/response-classic.md` (today's rules, moved) and `response-coded.md`: the rules above, and a table from each classic call in the samples to its `coded` call, as `fiber-v2.md` does for Fiber. The samples of auth, CRUD and upload are not copied.
- `backend-error-validation`, `backend-request-response`: keep only what is true for both; the bodies and code lists move to the two references.
- `backend-auth`: its endpoint table shows `classic` bodies; add the router line. The common codes hold the login cases, for example `4010001 INVALID_CREDENTIALS`.
- `backend-crud`, `backend-file-upload`: one router line each. Delete and logout write their body by hand today, so `coded` gets one helper for an answer with no entity.
- `structured-logging`, `backend-logging`, `observability`: no change. The log line already carries `err.code`; on `coded` it holds the 7 digits.

**3. Workflow**
- `project-profile`, `project-scaffold` (with `references/tasks.md`), `plan-contract`, `plan-be`, `plan-fe`, `plan-mobile`, `review-standards/modes/code.md`, and `agents-src/` for contract, backend, frontend and mobile. Then `tools/build-hosts.sh`.
- `plan-contract` adds `internal/errors/codes.go` to the contract task's `read-also:`, because that agent may read no other backend code.

**4. Frontend and mobile skills**

What the check of every frontend skill found:

| Skill | Today | Standard affected |
|---|---|---|
| `nextjs-server-actions` | Reads `status` and `details` from the body. Our Go body has `code` and `errors`, so a Go error becomes `INTERNAL` and a 422 never reaches the form fields | both |
| `start-server-functions` | `ApiError(status, code)` drops `errors[]`, and `failApi` throws only the code, so a 422 cannot name the field | both |
| `start-server-functions`, `crud.md` | Examples show `category_exists`, a code that neither standard sends | both |
| `frontend-i18n` | Falls back to `error.message`, which on `coded` shows `USER_EMAIL_ALREADY_EXISTS` to the user | `coded` |
| `tanstack-form`, `tanstack-query`, `frontend-theme-shadcn` | Call `translateError`, whose code list (`INVALID_ARGUMENT`) is not ours. Existing Vite apps only | neither; not changed |
| `frontend-filter-pattern` | Uses `failApi` | none of its own |
| `frontend-theme-mui`, `material-react-table`, `feature-architecture`, `zod-schema`, `zustand-store`, `nextjs-nuqs`, `react-tanstack-router` | Do not read the body | none |

4a. Fix the client for both standards (existing projects gain too):
- `nextjs-server-actions` (`SKILL.md`, `action-client.md`, `hooks-and-forms.md`): `AppServerError` carries the HTTP status and the Go `code`; `toFieldErrors` reads `errors[].field` and `errors[].tag` instead of cutting an English sentence.
- `start-server-functions` (`SKILL.md`, `auth-bff.md`, `crud.md`): `ApiError(status, code, { fields, detail })`. A 422 is returned to the form as data, `{ ok: false, code, fields }`, because a thrown error keeps only its message. A business error is returned the same way with its `detail`. Every other error keeps going through `failApi`.
- `tanstack-form`: one short section on putting server field errors under their inputs.

4b. One rule for text, in `frontend-i18n`, which the other skills link to:

| Answer | What the screen does | Translation key |
|---|---|---|
| `2xxxxxx` | Success toast with the screen's own text; the code is not needed | the feature's own key |
| `422xxxx` | Text under each field, by `errors[].tag` | `errors.field.<tag>` |
| ends `01` to `99` | The text of that code; no translation yet: `detail` | `common.errors.4090101` |
| ends `00` | By HTTP status: 401 to login, 403 to `/forbidden`, 404 not found, 5xx general text | `errors.http.<status>` (existing group) |
| unknown code | `detail`, plus the code | `errors.unknown` |

- A 7-digit code comes from Go. A word such as `request_failed`, `session_expired` or `UNAVAILABLE` is the client's own, for a case where Go did not answer.
- Never compare or show `message`. Never cut the code apart in a feature: one shared helper decides.
- `classic` keeps its keys (`common.errors.CONFLICT`) and its fallback.

4c. Mobile (Flutter):
- `flutter-app-architecture`: `ApiFailure` is the one place that reads `code` and `errors[]` and sets `messageKey`, by the same table. `flutter-app-state` and `flutter-app-testing` get an example with a code.
- An app that still shows `failure.message` (gap G1) must move to `messageKey` before it can use a `coded` backend.

4d. `project-scaffold/references/tasks.md`: FE-2 builds the client helper of the chosen standard and the common translations in every language; FE-4 tests a wrong password and a 422 on the login form.

**5. Tests and docs**
- `tools/test-starters.sh`: `coded` variants for auth (JWT), CRUD and the package architecture, on the three frameworks. The test applies the table of `response-coded.md`, so the table itself is tested.
- Body tests: success, validation, business, 404, 405, 413, malformed JSON, unknown error, `detail` on every answer, and the fixed sentence on a 5xx and a failed login.
- Frontend: the changed listings are type-checked and run in a throwaway Start app and a throwaway Next.js app against a scaffolded Go backend of each standard: success, 422 under the field, business error, 401, 500, unknown code.
- Flutter: only the listings are reviewed, unless a base app is available to build in.
- `README.md`, `docs/hosts.md`.

Order: 4a first, because it repairs existing projects and depends on nothing. Then 1, 2, 3, 4b to 4d, 5.

## Done when

- `tools/test-starters.sh` passes for both standards on the three frameworks, and `tools/check-plugin.sh` passes.
- A duplicate e-mail and a 422 show translated text in both frontend test apps, on both standards.
- `scaffold-be.sh` with its four old arguments gives a `classic` project whose response bodies are the same as before, compared body by body. One known difference: the starter's placeholder `Auth()` answers "authentication required" for a bad token too; `backend-auth` replaces that file anyway.
- Each mix in the table "What stops a mix" is a test case that must fail.
- An `AGENTS.md` without `Response:` is treated as `classic` when there is no `codes.go`.

## Not planned

- Moving an existing project to `coded`. It breaks every client that reads `code` or shows `message`, so it needs its own plan, for example a new `/api/v2`.
- Both standards in one backend.
- Numbers in a translated validation text ("at least 8"): the body has the `tag` but not its limit as a value. `errors[].message` has it in English, and the form checks the same rule first.
- The release: version number, commit and push are the user's decision.

## Risks

- The samples of auth, CRUD and upload stay written in `classic`, so an agent on `coded` still sees `classic` calls and must translate them by the table. A forgotten one does not compile. A second copy of every sample would drift.
- 99 modules, and 99 business cases per HTTP status in each module.
- Two branches can pick the same number. It is found at the first test after the merge, and one of them must renumber before release.
- The format follows Indonesia's SNAP in shape only. It is not SNAP compatible.
