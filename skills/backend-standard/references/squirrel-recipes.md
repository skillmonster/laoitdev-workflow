# Squirrel recipes

Read this when a query is more than a plain SELECT, INSERT, UPDATE or DELETE. Every recipe ran on PostgreSQL 17 and
MySQL 8.0. `b` is the builder of the project: `psql` (Dollar) on Postgres,
`squirrel.StatementBuilder` on MySQL (its default placeholder is `?`).

**Inner queries use plain `squirrel.Select`, never `psql`.** The outer builder numbers the placeholders once at the end; an
inner Dollar builder numbers its own from `$1` again and the arguments no longer match.

| Need | Write |
|---|---|
| Increment, computed value | `b.Update("items").Set("stock", squirrel.Expr("stock - ?", n)).Where(squirrel.And{squirrel.Eq{"id": id}, squirrel.GtOrEq{"stock": n}})` |
| OR, NOT NULL | `Where(squirrel.Or{squirrel.Eq{"a": 1}, squirrel.NotEq{"b": nil}})` |
| Join with an argument | `LeftJoin("tags t ON t.item_id = i.id AND t.kind = ?", kind)` |
| Many rows | `ins := b.Insert("tags").Columns("item_id", "kind")`, then `ins = ins.Values(id, k)` in a loop, one `ExecContext` |
| Row lock | `Suffix("FOR UPDATE")` or `Suffix("FOR UPDATE SKIP LOCKED")` |
| Aggregate | `b.Select("status", "COUNT(id)").From("items").GroupBy("status").Having("COUNT(id) > ?", n)` |
| Window function | `b.Select("id").Column("ROW_NUMBER() OVER (PARTITION BY status ORDER BY id) AS rn").From("items")` |

```go
// EXISTS and other subqueries: pass the inner builder as the argument
tagged := squirrel.Select("1").From("tags t").Where("t.item_id = i.id").Where(squirrel.Eq{"t.kind": kind})
q := b.Select("i.id").From("items i").Where(squirrel.Expr("EXISTS (?)", tagged))

// CTE
recent := squirrel.Select("id", "status").From("items").Where(squirrel.Gt{"id": after})
q := b.Select("status", "COUNT(id)").Prefix("WITH recent AS (?)", recent).From("recent").GroupBy("status")

// Derived table
q := b.Select("x.status").FromSelect(squirrel.Select("status").From("items").Where(squirrel.Eq{"id": ids}), "x")

// INSERT ... SELECT
q := b.Insert("tags").Columns("item_id", "kind").
    Select(squirrel.Select("id").Column("?", kind).From("items").Where(squirrel.Eq{"status": status}))

// CASE
q := b.Update("items").Set("status", squirrel.Case().When(squirrel.Eq{"stock": 0}, "'out'").Else("status")).
    Where(squirrel.Eq{"id": ids})
```

Only the engine differs here:

```go
// Upsert, Postgres
q := b.Insert("tags").Columns("item_id", "kind").Values(id, kind).
    Suffix("ON CONFLICT (item_id, kind) DO UPDATE SET hits = tags.hits + 1 RETURNING hits")

// Upsert, MySQL
q := b.Insert("tags").Columns("item_id", "kind").Values(id, kind).
    Suffix("ON DUPLICATE KEY UPDATE hits = hits + 1")

// Claim jobs from a queue, Postgres: one statement
free := squirrel.Select("id").From("items").Where(squirrel.Eq{"status": "queued"}).OrderBy("id").Limit(10).
    Suffix("FOR UPDATE SKIP LOCKED")
q := b.Update("items").Prefix("WITH free AS (?)", free).Set("status", "running").
    From("free").Where("items.id = free.id").Suffix("RETURNING items.id")
// Never `id IN (?)` with a LIMIT and SKIP LOCKED: Postgres may run the inner query once per row and claim far more
// than the limit (seen: 50 rows for LIMIT 5).

// Claim jobs, MySQL: in one transaction, SELECT the ids with that same `free` query, then UPDATE them by id
```

## When raw SQL is allowed

Only when the builder makes the query harder to read: a recursive CTE, several chained CTEs, `LATERAL`, `UNION` of
different shapes. Put the reason on the line above the string, and keep every value in `args`:

```go
// raw sql: recursive CTE, squirrel has no builder for it
const treeSQL = `
    WITH RECURSIVE tree AS (...)`
```

"Shorter", "the file next to it does it" and "it is only one query" are not reasons. Wrapping a whole statement in
`squirrel.Expr` is raw SQL too. Old raw queries stay until someone changes them; the changed one moves to Squirrel.
