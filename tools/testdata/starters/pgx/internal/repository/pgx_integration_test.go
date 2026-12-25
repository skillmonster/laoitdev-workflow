//go:build integration

package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/stdlib"
)

// The snippets of backend-postgres references/pgx.md.
func TestPgxReference(t *testing.T) {
	db, run := open(t)
	run(`CREATE EXTENSION IF NOT EXISTS btree_gist;
		CREATE TABLE items (id INT GENERATED ALWAYS AS IDENTITY PRIMARY KEY, name TEXT NOT NULL UNIQUE, stock INT NOT NULL DEFAULT 0,
			tags TEXT[] NOT NULL DEFAULT '{}', data JSONB NOT NULL DEFAULT '{}', price NUMERIC(15,2) NOT NULL DEFAULT 1.10);
		CREATE TABLE stays (room_id INT NOT NULL, during TSTZRANGE NOT NULL, EXCLUDE USING gist (room_id WITH =, during WITH &&))`)
	ctx := context.Background()
	fatal := func(err error) {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
	}
	code := func(err error) string {
		var pe *pgconn.PgError
		errors.As(err, &pe)
		if pe == nil {
			return ""
		}
		return pe.Code
	}

	type item struct {
		Name  string
		Stock int
	}
	items := []item{{"a", 1}, {"b", 2}}
	copyIn := func() (int64, error) {
		return db.CopyFrom(ctx, pgx.Identifier{"items"}, []string{"name", "stock"},
			pgx.CopyFromSlice(len(items), func(i int) ([]any, error) { return []any{items[i].Name, items[i].Stock}, nil }))
	}
	if n, err := copyIn(); err != nil || n != 2 {
		t.Fatalf("copy: %d %v", n, err)
	}
	if _, err := copyIn(); code(err) != "23505" {
		t.Fatalf("copy of a duplicate: %v", err)
	}
	fatal(pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { // upsert of many rows
		if _, err := tx.Exec(ctx, "CREATE TEMP TABLE incoming (name TEXT, stock INT) ON COMMIT DROP"); err != nil {
			return err
		}
		if _, err := tx.CopyFrom(ctx, pgx.Identifier{"incoming"}, []string{"name", "stock"}, pgx.CopyFromRows([][]any{{"b", 20}, {"c", 3}})); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, "INSERT INTO items (name, stock) SELECT name, stock FROM incoming ON CONFLICT (name) DO UPDATE SET stock = EXCLUDED.stock")
		return err
	}))
	count := func(where string) (n int) {
		fatal(db.QueryRow(ctx, "SELECT COUNT(id) FROM items WHERE "+where).Scan(&n))
		return
	}
	if count("true") != 3 || count("stock = 20") != 1 {
		t.Fatal("upsert through a temp table")
	}

	var b pgx.Batch
	b.Queue("UPDATE items SET stock = 99 WHERE name = $1", "a")
	b.Queue("INSERT INTO items (name) VALUES ($1)", "a") // duplicate: the update before it must go too
	if err := db.SendBatch(ctx, &b).Close(); code(err) != "23505" || count("stock = 99") != 0 {
		t.Fatalf("batch: %v, updated %d", err, count("stock = 99"))
	}

	type row struct {
		Name  string         `db:"name"`
		Tags  []string       `db:"tags"`
		Data  map[string]int `db:"data"`
		Price string         `db:"price"`
	}
	_, err := db.Exec(ctx, "UPDATE items SET tags = $1, data = $2 WHERE name = 'a'", []string{"x", "y"}, map[string]int{"k": 1})
	fatal(err)
	q, args, _ := psql.Select("name", "tags", "data", "price").From("items").Where("name = ANY(?)", []string{"a", "c"}).OrderBy("name").ToSql()
	rows, _ := db.Query(ctx, q, args...)
	got, err := pgx.CollectRows(rows, pgx.RowToStructByName[row])
	if err != nil || len(got) != 2 || len(got[0].Tags) != 2 || got[0].Data["k"] != 1 || got[0].Price != "1.10" {
		t.Fatalf("struct by name: %+v %v", got, err)
	}
	rows, _ = db.Query(ctx, "SELECT name FROM items")
	if _, err := pgx.CollectRows(rows, pgx.RowToStructByName[row]); err == nil {
		t.Fatal("a missing column went unnoticed")
	}

	day := func(d int) pgtype.Timestamptz {
		return pgtype.Timestamptz{Time: time.Date(2027, 1, d, 0, 0, 0, 0, time.UTC), Valid: true}
	}
	stay := func(from, to int) error {
		_, err := db.Exec(ctx, "INSERT INTO stays VALUES (1, $1)", pgtype.Range[pgtype.Timestamptz]{Lower: day(from), Upper: day(to), LowerType: pgtype.Inclusive, UpperType: pgtype.Exclusive, Valid: true})
		return err
	}
	fatal(stay(1, 3))
	fatal(stay(3, 5))
	if err := stay(2, 4); code(err) != "23P01" {
		t.Fatalf("overlap: %v", err)
	}

	func() { // a panic rolls back
		defer func() { _ = recover() }()
		_ = pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error { _, _ = tx.Exec(ctx, "DELETE FROM items"); panic("x") })
	}()
	if count("true") != 3 {
		t.Fatal("a panic did not roll back")
	}
	if tag, err := db.Exec(ctx, "INSERT INTO items (name) VALUES ('a') ON CONFLICT DO NOTHING"); err != nil || tag.RowsAffected() != 0 {
		t.Fatalf("idempotency insert: %v %v", tag, err)
	}
	if !errors.Is(pgx.ErrNoRows, sql.ErrNoRows) {
		t.Fatal("pgx.ErrNoRows no longer matches sql.ErrNoRows")
	}

	// LISTEN: woken by a commit, not by a rollback
	conn, err := db.Acquire(ctx)
	fatal(err)
	defer conn.Release()
	_, err = conn.Exec(ctx, "LISTEN jobs")
	fatal(err)
	send := func(id string, fail error) error {
		return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
			_, err := tx.Exec(ctx, "SELECT pg_notify($1, $2)", "jobs", id)
			return errors.Join(err, fail)
		})
	}
	_ = send("1", errors.New("rolled back"))
	fatal(send("2", nil))
	wait, cancel := context.WithTimeout(ctx, 3*time.Second)
	n, err := conn.Conn().WaitForNotification(wait)
	cancel()
	if err != nil || n.Payload != "2" {
		t.Fatalf("notification: %+v %v", n, err)
	}
	wait, cancel = context.WithTimeout(ctx, 100*time.Millisecond)
	_, err = conn.Conn().WaitForNotification(wait)
	cancel()
	if !errors.Is(err, context.DeadlineExceeded) {
		t.Fatalf("timed out wait: %v", err)
	}
	if _, err = conn.Exec(ctx, "SELECT 1"); err != nil {
		t.Fatalf("the connection does not survive a timed out wait: %v", err)
	}

	// the database/sql table of SKILL.md
	std := stdlib.OpenDBFromPool(db)
	defer std.Close()
	var tags []string
	fatal(std.QueryRow("SELECT tags FROM items WHERE name = 'a'").Scan(pgtype.NewMap().SQLScanner(&tags)))
	sc, err := std.Conn(ctx)
	fatal(err)
	defer sc.Close()
	fatal(sc.Raw(func(dc any) error {
		_, err := dc.(*stdlib.Conn).Conn().CopyFrom(ctx, pgx.Identifier{"items"}, []string{"name"}, pgx.CopyFromRows([][]any{{"std"}}))
		return err
	}))
	if len(tags) != 2 || count("name = 'std'") != 1 {
		t.Fatal("database/sql table")
	}
	var timeout, zone string
	fatal(db.QueryRow(ctx, "SELECT current_setting('statement_timeout'), current_setting('timezone')").Scan(&timeout, &zone))
	if timeout != "10s" || !strings.EqualFold(zone, "utc") {
		t.Fatalf("session settings: %s %s", timeout, zone)
	}
}
