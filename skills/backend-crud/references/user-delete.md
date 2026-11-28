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
        return fmt.Errorf("user not found")  // Check affected rows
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
        return fmt.Errorf("user not found")
    }

    return nil
}
```

## Service

```go
func (s *UserService) Delete(ctx context.Context, id int) error {
    // Check user exists
    existing, err := s.repo.GetByID(ctx, id)
    if err == sql.ErrNoRows {
        return errors.EntityNotFound("User", strconv.Itoa(id))
    }
    if err != nil {
        s.logger.Error("Failed to fetch user", zap.Int("id", id), utils.ErrField(err))
        return fmt.Errorf("failed to fetch user") // Generic message, no SQL details
    }

    // Log audit trail
    s.logger.Info("Deleting user",
        zap.Int("id", id),
        zap.String("username", existing.Username),
        zap.String("email", existing.Email))

    // Soft delete
    err = s.repo.Delete(ctx, id)
    if err != nil {
        s.logger.Error("Failed to delete user", zap.Int("id", id), utils.ErrField(err))
        return fmt.Errorf("failed to delete user") // Generic message, no SQL details
    }

    s.logger.Info("User deleted successfully", zap.Int("id", id))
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

    err = h.service.Delete(c.Context(), id)
    if err != nil {
        return utils.HandleError(c, err)
    }

    return utils.FlatSuccess(c, "User deleted successfully", nil)  // No data field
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
  "message": "User not found",
  "code": "USER_NOT_FOUND",
  "detail": "id: 999"
}
```

## Key Points

- Soft: UPDATE status='deleted', deleted_at | Hard: DELETE (permanent)
- Check exists first (404 if not), log audit trail
- Errors: `utils.HandleError()` for all service errors
- Check affected rows (0=not found)
- Filter deleted in list queries: `WHERE status != 'deleted'`
