# Response: coded

The answer of an API whose `AGENTS.md` says `Response: coded`, or that has `internal/errors/codes.go`. Do not read `response-classic.md`. Every answer carries a 7-digit `code`, a fixed `message` and a sentence, `detail`. What holds for both standards (which error is which status, never leak a database text, validate every input) is in `backend-error-validation`.

## Bodies

```json
{ "code": "2010100", "message": "USER_CREATED", "detail": "The user was created.", "user": { "id": 12 } }
```

```json
{ "code": "4000301", "message": "SALE_INSUFFICIENT_STOCK", "detail": "Only 3 left, but 5 requested." }
```

```json
{
  "code": "4220100", "message": "USER_VALIDATION_FAILED", "detail": "Some fields of the user are not valid.",
  "errors": [ { "field": "email", "tag": "email", "message": "email must be a valid email address" } ]
}
```

A list has its own key (`users`) and `pagination`. A delete or a logout has no entity. `code` is a string.

## Reading a code

`409` `01` `01` = HTTP status, module, case. In this order:

1. Starts with `2`: success.
2. Starts with `422`: validation. `errors[]` names the fields. One code per module, never one per field.
3. Ends in `00`: standard. The HTTP status says it all (`4040100 USER_NOT_FOUND`).
4. Ends in `01` to `99`: business. A rule of the project said no.

**Validation or business?** When the request alone shows that it is wrong, it is validation (a quantity of 0, an end before its start: a tag such as `gtfield`). When the database or a state must be asked, it is business (not enough stock, the e-mail is taken).

| Success | Meaning | Name |
|---|---|---|
| `200xx00` | one item | `USER_RETRIEVED` |
| `200xx01` | a list | `USER_LIST_RETRIEVED` |
| `200xx02` | updated | `USER_UPDATED` |
| `200xx03` | deleted | `USER_DELETED` |
| `200xx04` and up | an action of the module | `BOOKING_CANCELLED` |
| `201xx00` | created | `USER_CREATED` |

## The registry

Every code is in `internal/errors/`, with `Architecture: package` too. It is the one thing of a subject that does not live in its package: a number can only be checked against all the others in one place. The rule that returns the code stays with the subject.

- `codes.go`: the type, `register`, and module `00` (common: bad request, not signed in, login). In the starter.
- `codes_<subject>.go`: one file per module, numbered from `01` in the order they are added. Subjects are business subjects, not tables: `sales` and `sale_items` are both `03`.

```go
// internal/errors/codes_user.go
package errors

// Module 01: user
var (
	UserRetrieved     = register("2000100", "USER_RETRIEVED", "The user was loaded.")
	UserListRetrieved = register("2000101", "USER_LIST_RETRIEVED", "The users were loaded.")
	UserUpdated       = register("2000102", "USER_UPDATED", "The user was updated.")
	UserDeleted       = register("2000103", "USER_DELETED", "The user was deleted.")
	UserCreated       = register("2010100", "USER_CREATED", "The user was created.")

	UserNotFound              = register("4040100", "USER_NOT_FOUND", "The user does not exist.")
	UserEmailAlreadyExists    = register("4090101", "USER_EMAIL_ALREADY_EXISTS", "This e-mail is already in use.")
	UserUsernameAlreadyExists = register("4090102", "USER_USERNAME_ALREADY_EXISTS", "This username is already in use.")
	UserValidationFailed      = register("4220100", "USER_VALIDATION_FAILED", "Some fields of the user are not valid.")
)
```

Adding a code:

1. Look in the registry first. A new business code is for a case where the client must show or do something else; otherwise reuse the module's code.
2. Take the next free case of that status and module. Name it `MODULE_SUBJECT` in upper case (`ALREADY_EXISTS`, with the S); module `00` has no prefix; no value in the name (`USER_12_NOT_FOUND`).
3. Write `detail` as one plain English sentence for a person.
4. Put the same code, message and detail in the contract, and tell the frontend: every business code needs a translation in every language.

A published code never changes its meaning, and a removed one is never reused. `register` panics on a malformed or taken number or name, so two branches that took the same number fail the first test after the merge: renumber the one that is not released.

## In the code

| Need | Write |
|---|---|
| A standard or business error | `apperr.New(apperr.UserNotFound)` |
| The sentence needs values | `apperr.New(apperr.SaleInsufficientStock).WithDetail("Only %d left, but %d requested.", stock, quantity)` |
| Not signed in; anything unexpected | `apperr.Unauthenticated()`; `apperr.Internal()` |
| A 422 of the module | `utils.ValidateAs(h.validate, &req, apperr.UserValidationFailed)`; `utils.ValidateRequest` and `utils.PathID` give the common `4220000` |
| Success | `utils.FlatSuccessObject(c, apperr.UserCreated, "user", user)`, `utils.FlatSuccess` (list with pagination), `utils.FlatSuccessMessage` (no entity). The code sets the HTTP status |

`detail` holds only what this caller may see: never `err.Error()`, SQL, a stack trace or another user's data. A 5xx keeps its own sentence whatever `WithDetail` is given. A failed login has one fixed sentence, which does not tell which part was wrong. A client may show `detail`, and never compares it.

## From a classic sample to coded

The samples of the sibling skills are written in `classic`. Copy one, replace every call below, add the import of `internal/errors` where it is missing, and run `gofmt`. A classic call that is left does not compile here, except the text in a test. `tools/test-starters.sh` applies this very table to every sample.

| Classic sample | Coded |
|---|---|
| `apperr.NewInternalError("...")` (any text) | `apperr.Internal()` |
| `apperr.Unauthorized("authentication required")` | `apperr.Unauthenticated()` |
| `apperr.Unauthorized("invalid username or password")` | `apperr.New(apperr.InvalidCredentials)` |
| `apperr.Forbidden("you do not have permission to do this")` | `apperr.New(apperr.Forbidden)` |
| `apperr.Forbidden("no account for this login")` | `apperr.New(apperr.NoAccount)` |
| `apperr.TooManyRequests("too many login attempts, try again later")` | `apperr.New(apperr.TooManyLogins)` |
| `apperr.NewBusinessError("invalid request body")` | `apperr.New(apperr.BadRequest)` |
| `apperr.NewBusinessError("invalid query")` | `apperr.New(apperr.BadRequest)` |
| `apperr.NewBusinessError("Idempotency-Key header is required (8-128 characters)")` | `apperr.New(apperr.BadRequest).WithDetail("Idempotency-Key header is required (8-128 characters).")` |
| `apperr.EntityNotFound("user", id)` | `apperr.New(apperr.UserNotFound)` |
| `apperr.EntityExists("user", "email")` | `apperr.New(apperr.UserEmailAlreadyExists)` |
| `apperr.EntityExists("user", "username")` | `apperr.New(apperr.UserUsernameAlreadyExists)` |
| `apperr.EntityNotFound("booking", id)` | `apperr.New(apperr.BookingNotFound)` |
| `apperr.NewBusinessError("booking is already cancelled")` | `apperr.New(apperr.BookingAlreadyCancelled)` |
| `apperr.NewBusinessError("the event has already started")` | `apperr.New(apperr.BookingEventStarted)` |
| `utils.FlatSuccessCreated(` | `utils.FlatSuccessObject(` |
| `(c, "User created successfully"` | `(c, apperr.UserCreated` |
| `(c, "User retrieved successfully"` | `(c, apperr.UserRetrieved` |
| `(c, "Users retrieved successfully"` | `(c, apperr.UserListRetrieved` |
| `(c, "User updated successfully"` | `(c, apperr.UserUpdated` |
| `(c, "User deleted successfully"` | `(c, apperr.UserDeleted` |
| `(c, "login successful"` | `(c, apperr.LoggedIn` |
| `(c, "logged out"` | `(c, apperr.LoggedOut` |
| `(c, "profile loaded"` | `(c, apperr.ProfileRetrieved` |
| `(c, "booking cancelled"` | `(c, apperr.BookingCancelled` |
| `(c, "File uploaded successfully"` | `(c, apperr.FileUploaded` |
| `"invalid username or password"` (in a test) | `"INVALID_CREDENTIALS"` |

By hand, because it depends on the module: `utils.ValidateRequest(h.validate, &req)` becomes `utils.ValidateAs(h.validate, &req, apperr.UserValidationFailed)`; and every other text of a file-upload sample gets a code of the module that owns the file. The booking and file codes of the samples:

```go
// internal/errors/codes_booking.go
package errors

// Module 02: booking
var (
	BookingCancelled        = register("2000204", "BOOKING_CANCELLED", "The booking was cancelled.")
	BookingAlreadyCancelled = register("4000201", "BOOKING_ALREADY_CANCELLED", "The booking is already cancelled.")
	BookingEventStarted     = register("4000202", "BOOKING_EVENT_STARTED", "The event has already started.")
	BookingNotFound         = register("4040200", "BOOKING_NOT_FOUND", "The booking does not exist.")
)
```

```go
// internal/errors/codes_file.go
package errors

// Module 03: file
var (
	FileUploaded = register("2000304", "FILE_UPLOADED", "The file was uploaded.")
)
```

## Never

- A body written by hand (`c.JSON` with `message` or `code`) or a framework error (`fiber.NewError`, `echo.NewHTTPError`): they compile and leave the standard. `python3 <plugin-root>/tools/check-response.py <repo>` finds them.
- HTTP 200 with an error code in the body.
- A code built at run time or taken from a string.
