# PUT/Update Example - User

Update user with existence check and duplicate validation.

## Request DTO

```go
type UpdateUserRequest struct {
    FullName    string  `json:"full_name" validate:"required,min=2,max=100"`
    Email       string  `json:"email" validate:"required,email"`
    PhoneNumber *string `json:"phone_number" validate:"omitempty,min=8,max=20"` // Optional - pointer
    Avatar      *string `json:"avatar" validate:"omitempty,url"`                // Optional - pointer
    Role        string  `json:"role" validate:"required,oneof=admin user"`
    Status      string  `json:"status" validate:"required,oneof=active inactive"`
}
```

## Repository

```go
func (r *UserRepository) Update(ctx context.Context, id int, req *models.UpdateUserRequest) error {
    query := squirrel.Update("users").
        Set("full_name", req.FullName).
        Set("email", req.Email).
        Set("phone_number", req.PhoneNumber).  // Can be nil - will set NULL
        Set("avatar", req.Avatar).              // Can be nil - will set NULL
        Set("role", req.Role).
        Set("status", req.Status).
        Set("updated_at", time.Now()).
        Where(squirrel.Eq{"id": id}).
        PlaceholderFormat(squirrel.Question)

    sqlStr, args, _ := query.ToSql()
    result, err := r.db.ExecContext(ctx, sqlStr, args...)
    if err != nil {
        return fmt.Errorf("update user: %w", err)
    }

    rowsAffected, _ := result.RowsAffected()
    if rowsAffected == 0 {
        return sql.ErrNoRows // no such id
    }

    return nil
}
```

## Service

```go
func (s *UserService) Update(ctx context.Context, id int, req *models.UpdateUserRequest) (*models.User, error) {
    // Check user exists
    existing, err := s.repo.GetByID(ctx, id)
    if stderrors.Is(err, sql.ErrNoRows) { // stderrors is the standard "errors" package
        return nil, errors.EntityNotFound("User", id)
    }
    if err != nil {
        utils.Logger(ctx).Error("user update failed",
            zap.String("event", "user.update"),
            zap.String("step", "fetch"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to fetch user") // Generic message, no SQL details
    }

    // Check email duplicate if changed
    if req.Email != existing.Email {
        duplicate, err := s.repo.GetByEmail(ctx, req.Email)
        if err != nil {
            utils.Logger(ctx).Error("user update failed",
                zap.String("event", "user.update"),
                zap.String("step", "check_email"),
                utils.IDField("user_id", id),
                utils.ErrField(err))
            return nil, errors.NewInternalError("failed to check email") // Generic message, no SQL details
        }
        if duplicate != nil && duplicate.ID != id {
            return nil, errors.EntityExists("User", "email") // 409
        }
    }

    // Update user
    err = s.repo.Update(ctx, id, req)
    if err != nil {
        utils.Logger(ctx).Error("user update failed",
            zap.String("event", "user.update"),
            zap.String("step", "update"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to update user") // Generic message, no SQL details
    }

    // Fetch updated user
    user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        utils.Logger(ctx).Error("user update failed",
            zap.String("event", "user.update"),
            zap.String("step", "fetch_updated"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to fetch user") // Generic message, no SQL details
    }
    return user, nil
}
```

## Handler

```go
func (h *UserHandler) UpdateUser(c *fiber.Ctx) error {
    id, err := utils.PathID(c.Params("id"), math.MaxInt32)
    if err != nil {
        return err // typed 422 on field id, written by ErrorHandler
    }

    var req models.UpdateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return errors.NewBusinessError("invalid request body") // 400: malformed JSON, written by ErrorHandler
    }

    if err := utils.ValidateRequest(h.validate, &req); err != nil {
        return utils.HandleError(c, err) // 422; the request line logs it
    }

    user, err := h.service.Update(c.UserContext(), id, &req)
    if err != nil {
        return utils.HandleError(c, err)
    }

    return utils.FlatSuccessObject(c, "User updated successfully", "user", user)  // Use specific entity name
}
```

## Testing

```bash
curl -X PUT -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"full_name":"Jane Smith","email":"jane.smith@example.com","role":"admin","status":"active"}' \
  http://localhost:8080/api/v1/users/2
```

**Response (200 OK):**
```json
{
  "message": "User updated successfully",
  "user": {
    "id": 2,
    "username": "jane.doe",
    "email": "jane.smith@example.com",
    "full_name": "Jane Smith",
    "role": "admin",
    "status": "active"
  }
}
```

**Not Found (404):**
```json
{
  "message": "User 999 not found",
  "code": "NOT_FOUND"
}
```

**Duplicate (409):**
```json
{
  "message": "User with this email already exists",
  "code": "CONFLICT"
}
```

**Validation Error (422):**
```json
{
  "message": "validation failed",
  "code": "VALIDATION_FAILED",
  "errors": [
    {
      "field": "email",
      "tag": "email",
      "message": "email must be a valid email address"
    }
  ]
}
```

## Key Points

- Check exists first (404 if not), then duplicates only if changed (409 if exists)
- Validation: `utils.ValidateRequest()` → `utils.HandleError()` (the request line logs it)
- Errors: `utils.HandleError()` for all service errors
- Check affected rows (0=not found), fetch updated entity
- Return 200 with specific entity name
