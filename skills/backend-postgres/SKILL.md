---
name: backend-postgres
description: >-
  PostgreSQL + SQL conventions for Go backends on Squirrel and pgx through database/sql: $1 placeholders, INSERT ... RETURNING, schema design (identity or uuid keys, text, timestamptz vs date, jsonb, CHECK over ENUM), indexes (FK, partial, GIN), transactional migrations, row locks, mapping Postgres error codes. Use it whenever you write or review database code, design a table or migration, build a query, add an index, pick a column type or wire a transaction, even when the user only says "add a table", "write this query", "why is this slow" or shows a .sql file. Use it instead of backend-mysql when AGENTS.md says Database: postgres or go.mod requires github.com/jackc/pgx.
---

# Backend PostgreSQL & SQL

Same two goals as every database skill here: **safety** (no injection, no leaked schema, no
half-applied writes) and **predictable performance** (indexed access paths, no N+1, no `SELECT *`).
Queries live only in the repository layer — see backend-standard for why.

This is the Postgres sibling of backend-mysql. The layering, DTO and error rules in the other
backend skills stay the same; only the parts below change. The places where habits from MySQL break
are marked **(differs from MySQL)**.

## Driver and connection

Use pgx through `database/sql` (`github.com/jackc/pgx/v5/stdlib`, driver name `"pgx"`). That keeps
`*sql.DB`, `QueryContext`, `BeginTx` and `RowsAffected()` exactly as the sibling skills show, so
backend-crud samples work unchanged apart from the points in this file. The starter file is
`backend-standard/assets/internal/database/db_postgres.go`.

- Build the DSN with `net/url` so passwords with special characters are escaped.
- Set `timezone=UTC` on the connection so `timestamptz` values come back in UTC.
- `sslmode=disable` is fine locally; use `require` (or stricter) against shared or production
  databases — make it a config value, not a constant.

## Query builder: Squirrel

Build every SELECT/INSERT/UPDATE/DELETE with Squirrel and the **Dollar** placeholder format, through one
shared builder. Squirrel's own default is `?`, which fails at runtime on Postgres. The one exception is a
query nested inside another: build it with plain `squirrel.Select`, and the outer `psql` numbers everything.

Raw SQL strings are not used, however short the query and whatever the neighbouring file does. Anything beyond a plain
statement (upsert, lock, `EXISTS`, CTE, `INSERT ... SELECT`, many rows) has a tested recipe in
`backend-standard` `references/squirrel-recipes.md`; that file also names the few cases where raw SQL is allowed, with
`// raw sql: <reason>` above it. Before you finish, run `bash <plugin-root>/tools/check-raw-sql.sh <backend repo>`: it lists
new or changed raw SQL, and each hit is a failure.

```go
// internal/repository/builder.go — one builder for every repository
var psql = squirrel.StatementBuilder.PlaceholderFormat(squirrel.Dollar)

q := psql.Select("id", "name", "email").
    From("users").
    Where(squirrel.Eq{"status": UserStatusActive})

sqlStr, args, err := q.ToSql()
if err != nil {
    return nil, fmt.Errorf("build query: %w", err)
}
rows, err := r.db.QueryContext(ctx, sqlStr, args...)
```

- **INSERT** **(differs from MySQL)** — Postgres has no `LastInsertId()`. Ask for the generated
  values with `RETURNING` and scan them:

  ```go
  sqlStr, args, err := psql.Insert("users").
      Columns("email", "full_name").
      Values(req.Email, req.FullName).
      Suffix("RETURNING id, created_at").
      ToSql()
  if err != nil {
      return 0, fmt.Errorf("build insert: %w", err)
  }
  var id int64
  var createdAt time.Time
  if err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&id, &createdAt); err != nil {
      return 0, fmt.Errorf("create user: %w", err)
  }
  ```

- **UPDATE** — `psql.Update("t").Set(...).Where(squirrel.Eq{"id": id})`, then check
  `result.RowsAffected()` — **0 rows means the record was not found**. When the caller needs the new
  row, use `Suffix("RETURNING ...")` with `QueryRowContext` instead and treat `sql.ErrNoRows` as
  not found. There is no `ON UPDATE CURRENT_TIMESTAMP` **(differs from MySQL)**: set
  `updated_at` yourself, `Set("updated_at", squirrel.Expr("now()"))`.
- **DELETE** — `psql.Delete("t").Where(...)`, likewise check `RowsAffected()`.
- **Upsert** — `Suffix("ON CONFLICT (col) DO UPDATE SET ... RETURNING id")` when "create or
  update" is really what the feature means; don't emulate it with SELECT-then-INSERT.
- Never build SQL by string concatenation — it defeats parameterization and invites injection.

### Filters map to Squirrel

| Filter | Squirrel |
|---|---|
| Exact match | `squirrel.Eq{"col": v}` |
| IN list | `squirrel.Eq{"col": slice}` (expands to `IN ($1,$2,…)`) |
| Case-insensitive search **(differs from MySQL)** | `squirrel.ILike{"col": "%" + v + "%"}` — `LIKE` is case-sensitive in Postgres |
| Date range | `squirrel.GtOrEq{...}` / `squirrel.Lt{...}` |
| jsonb contains | `squirrel.Expr("data @> ?", jsonBytes)` (Squirrel rewrites `?` to `$n`) |

When a list endpoint filters, apply the **same filters/JOINs to the COUNT query and the SELECT
query** — otherwise pagination totals disagree with the rows returned. See backend-crud for the list
pattern.

## SQL standards

- **Parameterized always** — user values go in as `args`, never interpolated into the SQL string.
  Identifiers (column names for sorting) come from an allow-list map, never from the request.
- **Explicit columns** — never `SELECT *`.
- **`COUNT(id)` not `COUNT(*)`** — same convention as the MySQL skill, kept for consistency.
- **Explicit JOINs** — `INNER JOIN` for required relations, `LEFT JOIN` for optional ones (drives
  value-vs-pointer in the model; see backend-request-response).
- **Avoid functions on indexed columns in WHERE** — `WHERE created_at::date = ...` can't use a plain
  index; compare against a range, or index the expression.
- **Transactions for multi-table writes** — see below.

## Schema design (Postgres)

**Tables**

- Create the database with `ENCODING 'UTF8'` (stores Lao, Thai and every other script). Always a
  `PRIMARY KEY`. Normalize to 3NF; denormalize only with a measured reason.
- Use lowercase `snake_case` names and never quote identifiers — quoted names become
  case-sensitive and every query then has to quote them too.

**Columns**

| Purpose | Type |
|---|---|
| Auto PK | `BIGINT GENERATED ALWAYS AS IDENTITY` (not `SERIAL`) |
| UUID PK | `UUID` (native, 16 bytes) — default `gen_random_uuid()`, or generate a time-ordered UUIDv7 in the app for better index locality |
| Foreign key | match the parent PK type exactly |
| String | `TEXT`, with `CHECK (char_length(col) <= n)` when there is a real limit **(differs from MySQL)** |
| Money | `NUMERIC(15,2)` — never float |
| Boolean | `BOOLEAN` |
| Moment in time | `TIMESTAMPTZ NOT NULL DEFAULT now()` — stored as UTC; never plain `TIMESTAMP` |
| Calendar date (no time) | `DATE` — due dates, birthdays, sprint start/end; never a timestamp at midnight |
| Fixed value set | `TEXT` + `CHECK (col IN ('a','b'))`, mirrored by a Go custom type (see backend-request-response) **(differs from MySQL)** |
| Semi-structured data | `JSONB` (never `JSON`) |
| Case-insensitive unique text (email) | `TEXT` + unique index on `lower(col)` |

- Prefer `TEXT + CHECK` over `CREATE TYPE ... AS ENUM`: an enum type can't drop or rename a value
  without a table rewrite, while a CHECK constraint is replaced in one migration.
- `JSONB` is for data whose shape varies per row (for example per-column cell values). Anything you
  filter, join or constrain on regularly belongs in a real column; validate jsonb content in the
  service before writing it.
- Nullable column ⇒ pointer field in the Go model. Keep this alignment tight; it's what makes scans
  and JSON output correct. Scan `JSONB` into `[]byte` / `json.RawMessage` (or a type implementing
  `sql.Scanner`) and unmarshal in the repository.
- Avoid array columns for relations — use a join table so the relation has foreign keys and
  indexes. (Scanning Postgres arrays through `database/sql` also needs extra types.)
- Name columns meaningfully: `created_at`, not `ca`.

**Indexes**

- **Index every foreign key column yourself (differs from MySQL)** — Postgres does not create one
  automatically, and an unindexed FK makes joins and `ON DELETE` checks scan the child table.
- Index columns used in `WHERE` / `JOIN` / `ORDER BY`. Composite indexes: equality columns first,
  then the range/sort column; the leftmost-prefix rule applies.
- **Partial indexes** for soft delete and hot subsets:
  `CREATE UNIQUE INDEX uq_users_email ON users (lower(email)) WHERE deleted_at IS NULL;`
- **GIN** for `JSONB` containment (`jsonb_path_ops`) and for `%term%` search with the `pg_trgm`
  extension. A plain B-tree can't serve either.
- Naming: `idx_{table}_{columns}`, `uq_{table}_{columns}`, `fk_{child}_{parent}_{column}`,
  `ck_{table}_{rule}`.
- Verify access paths with `EXPLAIN (ANALYZE, BUFFERS)` on realistic data before assuming an index
  is used.

**Foreign keys and constraints**

- Choose `ON DELETE` deliberately: `CASCADE`, `SET NULL`, or `RESTRICT`.
- Put integrity rules the database can enforce into constraints (`CHECK`, `UNIQUE`, partial
  `UNIQUE`). The service still validates first so the user gets a friendly error; the constraint
  catches races.

## Migrations

- **One change per migration**, named `XXX_descriptive_name.sql` (zero-padded ordinal).
- **Postgres DDL is transactional (differs from MySQL)** — wrap each migration in `BEGIN; ... COMMIT;`
  so a failure leaves nothing half-applied. The exception is `CREATE INDEX CONCURRENTLY` (needed on
  large live tables to avoid blocking writes), which can't run inside a transaction: put it in its
  own migration without `BEGIN`.
- Use `IF NOT EXISTS` / `IF EXISTS` so re-runs are safe.
- Enable extensions in a migration (`CREATE EXTENSION IF NOT EXISTS pg_trgm;`), not by hand.
- Adding a `NOT NULL` column to a big table: add it nullable, backfill, then set `NOT NULL`.
- Test on a scratch database first; back up before running against production data.

```sql
-- 007_add_users_status_check.sql
BEGIN;
ALTER TABLE users ADD COLUMN IF NOT EXISTS status TEXT NOT NULL DEFAULT 'active';
ALTER TABLE users ADD CONSTRAINT ck_users_status CHECK (status IN ('active', 'inactive'));
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
COMMIT;
```

## Transactions

Any operation that writes to more than one table (or that reads-then-writes and must stay
consistent) runs in a transaction. Acquire, defer the rollback immediately, commit at the end — the
deferred rollback is a no-op after a successful commit, so it only fires on the error paths:

```go
tx, err := r.db.BeginTx(ctx, nil)
if err != nil {
    return fmt.Errorf("begin tx: %w", err)
}
defer tx.Rollback() // safe no-op after Commit; fires on any early return

// ... execute the statements against tx ...

if err := tx.Commit(); err != nil {
    return fmt.Errorf("commit tx: %w", err)
}
return nil
```

- The default isolation is **READ COMMITTED**. When a read decides a write (a per-board counter,
  "only one active row"), lock the row you read: `Suffix("FOR UPDATE")`, or do it in one statement
  (`UPDATE counters SET n = n + 1 WHERE board_id = $1 RETURNING n`). Prefer a partial unique index
  for "only one X" rules — it can't be raced.
- Lock rows in a consistent order (for example by id) across code paths to avoid deadlocks.
- Once any statement in a Postgres transaction fails, the transaction is aborted
  **(differs from MySQL)**: every later statement errors until rollback. Return on the first error.

## Mapping Postgres errors

Translate driver errors in the repository into the typed errors backend-error-validation expects.
Read the SQLSTATE code; never send constraint names or messages to the client.

```go
var pgErr *pgconn.PgError // github.com/jackc/pgx/v5/pgconn
if errors.As(err, &pgErr) {
    switch pgErr.Code {
    case "23505": // unique_violation
        return ErrDuplicate
    case "23503": // foreign_key_violation
        return ErrReferenced
    case "23514", "23502": // check_violation, not_null_violation
        return ErrInvalid
    }
}
if errors.Is(err, sql.ErrNoRows) {
    return ErrNotFound
}
```

`utils.ErrField(err)` logs the SQLSTATE and the constraint name, so the cause is findable; never log `pgErr.Detail`, it holds row values.

## Common pitfalls

**❌ Don't**
- Write a raw SQL string without `// raw sql: <reason>`, or a whole statement inside `squirrel.Expr`
- Use `squirrel.Question` in a query that is executed
- Call `LastInsertId()` — use `RETURNING`
- Rely on an FK index existing — create it
- Use `TIMESTAMP` without time zone, or store calendar dates as timestamps
- Use `CREATE TYPE ... AS ENUM` for value sets that may change
- `LIKE` for case-insensitive search, or `%term%` search without a trigram index
- `SELECT *` or `COUNT(*)`; filter the SELECT but not the matching COUNT
- Scan a nullable column into a non-pointer field
- Keep running statements after an error inside a transaction
- Put `CREATE INDEX CONCURRENTLY` inside `BEGIN ... COMMIT`

**✅ Do**
- One shared `psql` builder with `squirrel.Dollar`
- `RETURNING` for generated ids and timestamps; `RowsAffected()` (0 = not found) on UPDATE/DELETE
- `TIMESTAMPTZ` for moments, `DATE` for calendar dates, `TEXT + CHECK` for value sets, `JSONB` for
  per-row shapes
- Index FKs, WHERE/JOIN/ORDER BY columns; partial and GIN indexes where they fit; confirm with
  `EXPLAIN (ANALYZE, BUFFERS)`
- Transactional migrations; `FOR UPDATE` or single-statement updates for read-then-write
- Map SQLSTATE codes to typed errors in the repository
