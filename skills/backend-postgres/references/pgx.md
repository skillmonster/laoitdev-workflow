# pgx beyond a plain query

Read this when a task needs one of these; an ordinary read or write needs only `SKILL.md`. `db` is the `*pgxpool.Pool`, `psql` the Dollar builder. The calls ran on PostgreSQL 17 with pgx v5.14.0 (`tools/test-starters.sh --db` of this plugin); the PgBouncer notes on 1.26.2, except the last one.

## Many rows

| Rows | Use |
|---|---|
| up to about a thousand | one `INSERT` with several `Values` (`backend-standard` `references/squirrel-recipes.md`). A statement takes at most 65,535 parameters: rows × columns |
| more, plain insert | `CopyFrom`, 4 times faster than batched inserts for 20,000 rows. It is one statement: one bad row fails all, there is no `ON CONFLICT` and no `RETURNING` |
| more, with upsert | in one transaction: `CREATE TEMP TABLE ... ON COMMIT DROP`, `CopyFrom` into it, then `INSERT ... SELECT ... ON CONFLICT` |

```go
n, err := db.CopyFrom(ctx, pgx.Identifier{"items"}, []string{"name", "stock"},
	pgx.CopyFromSlice(len(items), func(i int) ([]any, error) { return []any{items[i].Name, items[i].Stock}, nil }))
```

Several different statements in one round trip: `pgx.Batch`. They run in one implicit transaction unless the batch holds its own. Close the result, or the connection never returns to the pool.

```go
var b pgx.Batch
b.Queue(sql1, args1...)
b.Queue(sql2, args2...)
if err := db.SendBatch(ctx, &b).Close(); err != nil { // the first error of any statement
	return fmt.Errorf("save order: %w", err)
}
```

## Types

| Postgres | Go | Note |
|---|---|---|
| `text[]`, `bigint[]` | `[]string`, `[]int64` | read and write directly; `Where("id = ANY(?)", ids)` sends one parameter however long the list is |
| nullable column | `*T` | no `sql.Null*` |
| `jsonb` | a struct, a map or `json.RawMessage` | encoded and decoded for you |
| `numeric` (money) | `string`, or a decimal type of the project | never `float64`, although it scans |
| `date` | `time.Time` at midnight UTC | send the client `2006-01-02`, not a timestamp |
| `tstzrange` | `pgtype.Range[pgtype.Timestamptz]` | "no two bookings overlap" is an exclusion constraint (`EXCLUDE USING gist (room_id WITH =, during WITH &&)`, extension `btree_gist`), violation `23P01` |

A slice goes in a `squirrel.Expr` or a `Where` string as one argument. `squirrel.Eq{"col": slice}` still expands to `IN ($1,$2,...)`.

## A struct per row

`pgx.CollectRows(rows, pgx.RowToStructByName[T])` fills a flat struct by its `db` tags and fails when a column or a field is missing, so a forgotten column is an error and not a zero. A nested object needs its own scan function (`backend-crud` `references/postgres.md`).

## Transactions

`pgx.BeginFunc` commits when the function returns nil and rolls back on an error or a panic. `pgx.BeginTxFunc` takes the isolation level: `pgx.TxOptions{IsoLevel: pgx.Serializable}`. With `RepeatableRead` or `Serializable` the caller repeats the whole function on `40001`, and at any level on `40P01` (deadlock), at most a few times. Nothing outside the database happens inside the function.

## LISTEN / NOTIFY

Use it to wake a worker sooner, never as the queue itself: a notification sent while nobody listens is lost. The rows are the queue (`FOR UPDATE SKIP LOCKED`, `backend-standard` `references/squirrel-recipes.md`), and the worker also looks on a timer. `NOTIFY` in a transaction is sent at its commit.

```go
// one connection, held for as long as the worker runs; count it in DB_MAX_OPEN_CONNS
conn, err := db.Acquire(ctx)
if err != nil {
	return fmt.Errorf("acquire: %w", err)
}
defer conn.Release()
// raw sql: LISTEN has no builder and takes no parameter
if _, err := conn.Exec(ctx, "LISTEN jobs"); err != nil {
	return fmt.Errorf("listen: %w", err)
}
for {
	wait, cancel := context.WithTimeout(ctx, 30*time.Second)
	_, err := conn.Conn().WaitForNotification(wait)
	cancel()
	if ctx.Err() != nil {
		return nil // shutdown
	}
	if err != nil && !errors.Is(err, context.DeadlineExceeded) {
		return fmt.Errorf("wait for notification: %w", err) // the caller starts again with a new connection
	}
	work(ctx) // woken or timed out: take what is there
}
```

Send with `db.Exec(ctx, "SELECT pg_notify($1, $2)", "jobs", id)`. The payload is an id, never personal data, at most 8,000 bytes.

## PgBouncer

Only for transaction pooling (`pool_mode = transaction`):

- It refuses the startup parameter `statement_timeout`. Delete that line of `Connect` and set it for the role: `ALTER ROLE app SET statement_timeout = '10s'`.
- pgx prepares statements by name. PgBouncer 1.21 and newer follows them when `max_prepared_statements` is above 0, and its default worked. On an older one set `pc.ConnConfig.DefaultQueryExecMode = pgx.QueryExecModeExec`. Avoid `QueryExecModeSimpleProtocol`: it puts the values into the SQL text on the client.
- `LISTEN`, session advisory locks and temp tables outside a transaction do not work through it. Give the worker a direct connection.
