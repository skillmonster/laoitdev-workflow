# Idempotency: a repeated request runs once

Use it where a repeat does harm: money, bookings, approvals, or a create where a second row is wrong. Not for `GET`, and not for a `PUT` or `DELETE` whose second run changes nothing.

## Contract
- The endpoint requires the header `Idempotency-Key` (8-128 characters). The client makes one UUID per user action and sends the **same** one on every retry, including after a reload where the action can be resumed.
- Missing or bad length: **400**. Same key with a different payload: **422**.
- A repeat of a successful request returns the same status and the same resource.

A key does not replace a business rule. "A bill is paid once" is still a unique constraint or a conditional `UPDATE ... WHERE status = 'unpaid'`: another device sends another key.

## Migration (MySQL)
```sql
CREATE TABLE idempotency_keys (
    user_id      BIGINT       NOT NULL,
    idem_key     VARCHAR(128) NOT NULL,
    request_hash CHAR(64)     NOT NULL,
    resource_id  BIGINT       NULL,
    created_at   TIMESTAMP    NOT NULL DEFAULT CURRENT_TIMESTAMP,
    PRIMARY KEY (user_id, idem_key)
);
```
The key is scoped to the user, so one user can never read another's result.

## Repository
The key row and the business write share **one transaction**. A second request with the same key blocks on the primary key until the first ends: after a commit it gets a duplicate error and replays; after a rollback it runs normally. No "in progress" state, no lock table. A failed request leaves no row, so its retry runs again.

```go
var ErrKeyReused = errors.New("idempotency key reused with another request")

// Create returns the payment id; a repeat of the same key returns the first id.
func (r *PaymentRepository) Create(ctx context.Context, userID int, key, hash string, p *models.Payment) (int, error) {
    tx, err := r.db.BeginTx(ctx, &sql.TxOptions{Isolation: sql.LevelRepeatableRead})
    if err != nil {
        return 0, fmt.Errorf("begin tx: %w", err)
    }
    defer tx.Rollback()

    q, args, err := squirrel.Insert("idempotency_keys").
        Columns("user_id", "idem_key", "request_hash").
        Values(userID, key, hash).ToSql()
    if err != nil {
        return 0, fmt.Errorf("build key insert: %w", err)
    }
    if _, err := tx.ExecContext(ctx, q, args...); err != nil {
        var myErr *mysql.MySQLError
        if errors.As(err, &myErr) && myErr.Number == 1062 { // only this insert means "repeat"
            tx.Rollback()
            return r.replay(ctx, userID, key, hash)
        }
        return 0, fmt.Errorf("insert key: %w", err)
    }

    q, args, err = squirrel.Insert("payments").
        Columns("user_id", "bill_id", "amount").
        Values(userID, p.BillID, p.Amount).ToSql()
    if err != nil {
        return 0, fmt.Errorf("build payment insert: %w", err)
    }
    res, err := tx.ExecContext(ctx, q, args...)
    if err != nil {
        return 0, fmt.Errorf("insert payment: %w", err)
    }
    id, err := res.LastInsertId()
    if err != nil {
        return 0, fmt.Errorf("payment id: %w", err)
    }

    q, args, err = squirrel.Update("idempotency_keys").Set("resource_id", id).
        Where(squirrel.Eq{"user_id": userID, "idem_key": key}).ToSql()
    if err != nil {
        return 0, fmt.Errorf("build key update: %w", err)
    }
    if _, err := tx.ExecContext(ctx, q, args...); err != nil {
        return 0, fmt.Errorf("update key: %w", err)
    }
    if err := tx.Commit(); err != nil {
        return 0, fmt.Errorf("commit tx: %w", err)
    }
    return int(id), nil
}

func (r *PaymentRepository) replay(ctx context.Context, userID int, key, hash string) (int, error) {
    q, args, err := squirrel.Select("request_hash", "resource_id").From("idempotency_keys").
        Where(squirrel.Eq{"user_id": userID, "idem_key": key}).ToSql()
    if err != nil {
        return 0, fmt.Errorf("build key select: %w", err)
    }
    var stored string
    var id int
    if err := r.db.QueryRowContext(ctx, q, args...).Scan(&stored, &id); err != nil {
        return 0, fmt.Errorf("read key: %w", err)
    }
    if stored != hash {
        return 0, ErrKeyReused
    }
    return id, nil
}
```

PostgreSQL (backend-postgres): `BIGINT`, `TEXT` and `TIMESTAMPTZ` columns, `psql` with Dollar, `pgx.BeginFunc`. Insert the key with `Suffix("ON CONFLICT DO NOTHING")`: the second request still waits for the first, then `tag.RowsAffected() == 0` means "repeat", so read the stored row in the same transaction. A unique violation instead would abort the transaction. The business insert ends in `RETURNING id`.

## Service
Hash the decoded request, not the raw body, so spacing and field order do not matter. The operation name keeps one key from matching across endpoints.

```go
body, err := json.Marshal(req)
if err != nil {
    // log, then return errors.NewInternalError
}
sum := sha256.Sum256(append([]byte("payment.create:"), body...))

id, err := s.repo.Create(ctx, userID, key, hex.EncodeToString(sum[:]), payment)
if errors.Is(err, repository.ErrKeyReused) {
    return nil, apperr.NewValidationError(apperr.FieldError{
        Field: "Idempotency-Key", Tag: "reused", Message: "key was already used for another request",
    })
}
```
Then fetch by `id` and return it, the same as any create.

## Handler
Read the `Idempotency-Key` header, refuse one outside 8 to 128 characters with a 400, and pass it to the service: see "Idempotency-Key" in `http-fiber.md` or `http-echo.md`.

## Outside the database
A call to a payment gateway or another service cannot roll back with the transaction. Save a `pending` record under the key first, commit, call the service with the same key, then store the result; a retry that finds `pending` asks the service for the status and does not charge again.

## Cleanup and tests
- Delete old keys on a schedule, keeping them longer than any client can still retry (start with 24 hours).
- Integration tests against a real database: same key twice gives one row and one id; two goroutines with the same key give one row; same key with another payload gives 422; a failed first try can be retried.
