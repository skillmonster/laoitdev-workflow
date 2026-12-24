# DELETE Example - User

Soft delete user with existence check and audit logging.

## Constants

```go
const (
    UserStatusDeleted = "deleted"
)
```

## Repository

```go
// Soft delete - UPDATE status to deleted
func (r *UserRepository) Delete(ctx context.Context, id int) error {
    query := squirrel.Update("users").
        Set("status", UserStatusDeleted).
        Set("deleted_at", time.Now()).
        Where(squirrel.Eq{"id": id}).
        PlaceholderFormat(squirrel.Question)

    sqlStr, args, _ := query.ToSql()
    result, err := r.db.ExecContext(ctx, sqlStr, args...)
    if err != nil {
        return fmt.Errorf("delete user: %w", err)
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return sql.ErrNoRows // no such id
    }

    return nil
}

// Hard delete (if needed)
func (r *UserRepository) HardDelete(ctx context.Context, id int) error {
    query := squirrel.Delete("users").
        Where(squirrel.Eq{"id": id}).
        PlaceholderFormat(squirrel.Question)

    sqlStr, args, _ := query.ToSql()
    result, err := r.db.ExecContext(ctx, sqlStr, args...)
    if err != nil {
        return fmt.Errorf("hard delete user: %w", err)
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return sql.ErrNoRows
    }

    return nil
}
```

## Service

```go
func (s *UserService) Delete(ctx context.Context, id int) error {
    // Check user exists
    _, err := s.repo.GetByID(ctx, id)
    if stderrors.Is(err, sql.ErrNoRows) { // stderrors is the standard "errors" package
        return errors.EntityNotFound("User", id)
    }
    if err != nil {
        utils.Logger(ctx).Error("user delete failed",
            zap.String("event", "user.delete"),
            zap.String("step", "fetch"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return errors.NewInternalError("failed to fetch user") // Generic message, no SQL details
    }

    // Soft delete
    err = s.repo.Delete(ctx, id)
    if err != nil {
        utils.Logger(ctx).Error("user delete failed",
            zap.String("event", "user.delete"),
            zap.String("step", "soft_delete"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return errors.NewInternalError("failed to delete user") // Generic message, no SQL details
    }

    // One audit line, after it happened; actor_id is already on the request logger
    utils.Logger(ctx).Info("user deleted", zap.String("event", "user.delete"), utils.IDField("user_id", id))
    return nil
}
```

## Handler

```go
func (h *UserHandler) DeleteUser(c *fiber.Ctx) error {
    id, err := utils.PathID(c.Params("id"), math.MaxInt32)
    if err != nil {
        return err // typed 422 on field id, written by ErrorHandler
    }

    err = h.service.Delete(c.UserContext(), id)
    if err != nil {
        return utils.HandleError(c, err)
    }

    return c.JSON(fiber.Map{"message": "User deleted successfully"})  // No data field
}
```

## Testing

```bash
curl -X DELETE -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users/2
```

**Response (200 OK):**
```json
{
  "message": "User deleted successfully"
}
```

**Not Found (404):**
```json
{
  "message": "User 999 not found",
  "code": "NOT_FOUND"
}
```

## Key Points

- Soft: UPDATE status='deleted', deleted_at | Hard: DELETE (permanent)
- Check exists first (404 if not), log audit trail
- Errors: `utils.HandleError()` for all service errors
- Check affected rows (0=not found)
- Filter deleted in list queries: `WHERE status != 'deleted'`
