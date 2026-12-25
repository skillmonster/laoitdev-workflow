---
name: backend-mysql
description: >-
  MySQL + SQL conventions for Go backends using the Squirrel query builder: parameterized queries,
  schema design (InnoDB, utf8mb4, PKs/FKs), indexing, migrations, and transactions. Use this
  whenever you write or review database code, design a table or migration, build a query, add an
  index, decide a column type, or wire up a transaction in a Go/MySQL service — even if the user
  only says "add a table", "write this query", "why is this slow", "create a migration", or shows a
  `.sql` file or a `squirrel.Select(...)` without naming MySQL explicitly.
---

# Backend MySQL & SQL

Two goals drive every rule here: **safety** (no injection, no leaked schema, no half-applied writes)
and **predictable performance** (indexed access paths, no N+1, no `SELECT *`). Queries live only in
the repository layer — see backend-standard for why.

## Query builder: Squirrel

Build every SELECT/INSERT/UPDATE/DELETE with Squirrel. Its default placeholder is the `?` MySQL wants; the samples
set it explicitly so that a query copied to or from a Postgres project shows which one it uses.

Raw SQL strings are not used, however short the query and whatever the neighbouring file does. Anything beyond a plain
statement (upsert, lock, `EXISTS`, CTE, `INSERT ... SELECT`, many rows) has a tested recipe in
`backend-standard` `references/squirrel-recipes.md`; that file also names the few cases where raw SQL is allowed, with
`// raw sql: <reason>` above it. Before you finish, run `bash <plugin-root>/tools/check-raw-sql.sh <backend repo>`: it lists
new or changed raw SQL, and each hit is a failure.

```go
q := squirrel.Select("id", "name", "email").
    From("users").
    Where(squirrel.Eq{"status": UserStatusActive}).
    PlaceholderFormat(squirrel.Question)   // MySQL uses ?

sqlStr, args, err := q.ToSql()
if err != nil {
    return nil, fmt.Errorf("build query: %w", err)
}
rows, err := r.db.QueryContext(ctx, sqlStr, args...)
```

- **INSERT** — `squirrel.Insert("t").Columns(...).Values(...)`, then `result.LastInsertId()`
- **UPDATE** — `squirrel.Update("t").Set(...).Where(squirrel.Eq{"id": id})`, then check
  `result.RowsAffected()` — **0 rows means the record was not found**, but only with
  `clientFoundRows=true` in the DSN (the starter's `db.go` sets it): without it MySQL reports 0
  for an UPDATE that matched a row and changed nothing
- **DELETE** — `squirrel.Delete("t").Where(...)`, likewise check `RowsAffected()`
- Never build SQL by string concatenation — it defeats parameterization and invites injection.

### Filters map to Squirrel

| Filter | Squirrel |
|---|---|
| Exact match | `squirrel.Eq{"col": v}` |
| IN list | `squirrel.Eq{"col": slice}` |
| Partial / search | `squirrel.Like{"col": utils.LikeContains(v)}` (escapes `%` and `_`) |
| Date range | `squirrel.GtOrEq{...}` / `squirrel.LtOrEq{...}` |

When a list endpoint filters, apply the **same filters/JOINs to the COUNT query and the SELECT
query** — otherwise pagination totals disagree with the rows returned. See backend-crud for the list
pattern.

## SQL standards

- **Parameterized always** — user values go in as `args`, never interpolated into the SQL string.
- **Explicit columns** — never `SELECT *`. Explicit columns keep scans stable when the schema grows
  and avoid pulling large/blob columns you don't need.
- **`COUNT(id)` not `COUNT(*)`** — counts an indexed non-null column.
- **Explicit JOINs** — `INNER JOIN` for required relations, `LEFT JOIN` for optional ones (drives
  value-vs-pointer in the model; see backend-request-response).
- **Avoid functions on indexed columns in WHERE** — `WHERE DATE(created_at) = ...` can't use the
  index; compare against a range instead.
- **Transactions for multi-table writes** — see below.

## Schema design (MySQL)

**Tables**

- `ENGINE=InnoDB`, `CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci`, always a `PRIMARY KEY`.
- Collation decides what "the same text" means. `utf8mb4_unicode_ci` equates `Cafe` and `Café`,
  Lao names that differ only by a tone mark, and every emoji with every other emoji, so a UNIQUE
  text column (a name, a code) chooses its collation on purpose: `utf8mb4_0900_as_cs`
  (accent- and case-sensitive) or `utf8mb4_bin` (byte-exact), stated in the migration. The plan's
  Grill asks "which spellings count as the same" for every unique text field.
- Normalize to 3NF as the default; denormalize only with a measured reason.

**Columns**

| Purpose | Type |
|---|---|
| Auto PK | `INT AUTO_INCREMENT` (or `BIGINT` if you'll exceed ~2.1B rows) |
| UUID PK | `CHAR(36)` |
| Foreign key | match the parent PK type exactly |
| String | `VARCHAR(n)` with a real bound |
| Money | `DECIMAL(15,2)` — never float |
| Boolean | `TINYINT(1)` |
| Timestamps | `TIMESTAMP DEFAULT CURRENT_TIMESTAMP` |
| Fixed value set | `ENUM(...)` (mirror it with a Go custom type — see backend-request-response) |

- Nullable column ⇒ pointer field in the Go model. Keep this alignment tight; it's what makes scans
  and JSON output correct.
- Name columns meaningfully: `created_at`, not `ca`.

**Indexes**

- Index every foreign key and every column used in `WHERE` / `JOIN` / `ORDER BY`.
- Composite indexes: most selective column first, and remember the leftmost-prefix rule.
- Naming: `idx_{column}` (or `idx_{col1}_{col2}` for composite).
- Verify access paths with `EXPLAIN` before assuming an index is used.

**Foreign keys**

- Naming: `fk_{child}_{parent}_{column}`.
- Choose `ON DELETE` behavior deliberately: `CASCADE`, `SET NULL`, or `RESTRICT`.
- Always index the FK column (MySQL requires it, and it keeps joins fast).

## Migrations

- **One change per migration**, named `XXX_descriptive_name.sql` (zero-padded ordinal).
- Use `IF NOT EXISTS` / `IF EXISTS` so re-runs are safe.
- Wrap DDL/DML in a transaction where the engine supports it; keep a rollback path.
- Test on a scratch database first; back up before running against production data.

```sql
-- 007_add_users_status_index.sql
CREATE INDEX IF NOT EXISTS idx_users_status ON users (status);
```

## Transactions

Any operation that writes to more than one table (or that reads-then-writes and must stay
consistent) runs in a transaction. Acquire, defer the rollback immediately, commit at the end — the
deferred rollback is a no-op after a successful commit, so it only fires on the error paths:

```go
tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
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

A transaction that reads more than once, or reads then writes, states its isolation level in the
begin options, as above; it does not rely on the server default. A fake driver in tests must
implement `BeginTx` to accept those options.

## Common pitfalls

**❌ Don't**
- Write a raw SQL string without `// raw sql: <reason>`, or a whole statement inside `squirrel.Expr`
- Use `squirrel.Dollar` — MySQL does not know `$1`
- `SELECT *` or `COUNT(*)`
- String-concatenate user input into SQL
- Filter/JOIN the SELECT but not the matching COUNT
- Scan a nullable column into a non-pointer field
- Skip `RowsAffected()` on UPDATE/DELETE and miss "not found"
- Multi-table write without a transaction
- Wrap a function around an indexed column in WHERE

**✅ Do**
- Squirrel + `squirrel.Question` for every query
- Explicit columns, `COUNT(id)`, parameterized args
- Same filters/JOINs on COUNT and SELECT
- Pointer fields for nullable columns
- Check `RowsAffected()` (0 = not found)
- `defer tx.Rollback()` right after `BeginTx`
- Index FKs and WHERE/JOIN/ORDER BY columns; confirm with `EXPLAIN`
