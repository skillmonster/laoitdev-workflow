# Breaking-change checklist

Run this against `git diff main...HEAD` before opening a PR.

A change is breaking if **a consumer that worked before this merge will fail
after it, without someone taking action.** Consumers here are: the SPA calling
the API, other services, the deployment environment, and the humans with
existing accounts and saved data.

Go through every section. If any line trips, the commit needs `!` and a
`BREAKING CHANGE:` footer explaining what the consumer must do.

## HTTP API

- [ ] A field removed from a response body, or renamed
- [ ] A field's type changed (`string` → `number`, scalar → array, nullable
      where it was not)
- [ ] A field's *meaning* changed while the name stayed — the quietest and
      most dangerous form. E.g. `total` switched from gross to net.
- [ ] A request field became required, or gained a stricter validation rule
- [ ] An endpoint path or method changed, or an endpoint was removed
- [ ] A status code for an existing condition changed (200 → 202, 404 → 400)
- [ ] Error response shape changed, if clients branch on it
- [ ] Default page size, sort order, or filter semantics changed
- [ ] Pagination contract changed (offset → cursor)

Adding an optional response field is **not** breaking. Adding an optional
request field is **not** breaking. Adding a whole new endpoint is `feat:`.

## Database

- [ ] A column or table dropped, or renamed
- [ ] A column's type narrowed (`TEXT` → `VARCHAR(50)`, nullable → `NOT NULL`)
- [ ] A `NOT NULL` column added without a default to a table with existing rows
- [ ] A unique constraint or foreign key added that existing data may violate
- [ ] A migration that cannot be rolled back
- [ ] An enum value removed, or its stored representation changed
- [ ] Data backfilled in a way that changes what existing queries return

A migration that is additive and reversible is not breaking. If a migration is
destructive but you can ship it as expand → migrate → contract across
releases, do that instead and each step stays non-breaking.

## Auth and permissions

- [ ] A role or permission renamed, removed, or its scope narrowed
- [ ] An endpoint that was public now requires auth, or requires a new role
- [ ] Token claim structure changed, or a claim the client reads was removed
- [ ] Session, cookie, or SSO configuration changed such that existing
      sessions are invalidated
- [ ] The mapping between identity provider subject and internal user changed

Any change where **a user who could log in yesterday cannot today**, or could
reach a page yesterday and gets 403 today, is breaking even if no code
signature changed.

## Configuration and deployment

- [ ] A new required environment variable with no safe default
- [ ] An env var renamed or its expected format changed
- [ ] A new required external service, port, or volume
- [ ] Container startup, health check, or build command changed
- [ ] A default changed such that an existing deployment behaves differently
      after redeploy with unchanged config

This section catches the failure mode where the code is fine and the deploy
dies. It counts.

## Shared modules

If other repos import this code:

- [ ] An exported function, type, or constant removed or renamed
- [ ] A function signature changed — parameter added, order changed, return
      type changed
- [ ] An interface gained a method
- [ ] Exported struct field removed or retyped
- [ ] Behaviour of an exported function changed in a way callers rely on

## Frontend

Usually the frontend is a consumer, not a producer — so most changes are not
breaking. Exceptions:

- [ ] A route path removed or changed, breaking bookmarks and external links
- [ ] Persisted local state (localStorage, saved filters, saved views) whose
      shape changed without a migration
- [ ] A change to a shared component's props, if other teams consume it

## Not breaking

State these plainly when they come up, so people stop over-flagging:

- Internal refactoring with identical observable behaviour
- Adding an optional field, endpoint, column, or config value
- Performance improvements
- Log format, metric names, internal helper signatures
- Anything behind a feature flag that is off by default
- UI copy, layout, or styling changes — annoying, not breaking

## When it is genuinely unclear

Ask one question: **name the consumer that breaks, and the call that fails.**

If you can name both, it is breaking. If you cannot name either, it is not —
say so and move on rather than flagging defensively. Over-flagging inflates
major versions until the number stops carrying information, which costs as
much as under-flagging.

If it is breaking but avoidable, propose the avoidance: keep the old field
alongside the new one, deprecate it in the changelog, and remove it in a later
release that is breaking on purpose. That is usually the better PR.
