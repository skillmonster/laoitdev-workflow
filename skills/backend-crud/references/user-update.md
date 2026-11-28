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
        return fmt.Errorf("user not found")  // Check affected rows
    }

    return nil
}
```

## Service

```go
func (s *UserService) Update(ctx context.Context, id int, req *models.UpdateUserRequest) (*models.User, error) {
    // Check user exists
    existing, err := s.repo.GetByID(ctx, id)
    if err == sql.ErrNoRows {
        return nil, errors.EntityNotFound("User", strconv.Itoa(id))
    }
    if err != nil {
        s.logger.Error("Failed to fetch user", zap.Int("id", id), utils.ErrField(err))
        return nil, fmt.Errorf("failed to fetch user") // Generic message, no SQL details
    }

    // Check email duplicate if changed
    if req.Email != existing.Email {
        duplicate, err := s.repo.GetByEmail(ctx, req.Email)
        if err != nil {
            s.logger.Error("Failed to check email", zap.String("email", req.Email), utils.ErrField(err))
            return nil, fmt.Errorf("failed to check email") // Generic message, no SQL details
        }
        if duplicate != nil && duplicate.ID != id {
            return nil, errors.NewBusinessError(
                "EMAIL_ALREADY_EXISTS",
                "Email already exists",
                fmt.Sprintf("email: %s", req.Email))
        }
    }

    // Update user
    err = s.repo.Update(ctx, id, req)
    if err != nil {
        s.logger.Error("Failed to update user", zap.Int("id", id), utils.ErrField(err))
        return nil, fmt.Errorf("failed to update user") // Generic message, no SQL details
    }

    // Fetch updated user
    user, err := s.repo.GetByID(ctx, id)
    if err != nil {
        s.logger.Error("Failed to fetch updated user", zap.Int("id", id), utils.ErrField(err))
        return nil, fmt.Errorf("failed to fetch user") // Generic message, no SQL details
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
        // Expected client mistake — log at Warn (not Error) so you can see which fields failed.
        h.logger.Warn("request validation failed",
            zap.String("operation", "UpdateUser"),
            utils.ErrField(err))
        return utils.HandleError(c, err)
    }

    user, err := h.service.Update(c.Context(), id, &req)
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
  "message": "User not found",
  "code": "USER_NOT_FOUND",
  "detail": "id: 999"
}
```

**Duplicate (409):**
```json
{
  "message": "Email already exists",
  "code": "EMAIL_ALREADY_EXISTS",
  "detail": "email: john@example.com"
}
```

**Validation Error (422):**
```json
{
  "message": "Validation failed",
  "code": "VALIDATION_FAILED",
  "errors": [
    {
      "field": "email",
      "tag": "email",
      "message": "Email must be a valid email address",
      "value": "invalid-email"
    }
  ]
}
```

## Key Points

- Check exists first (404 if not), then duplicates only if changed (409 if exists)
- Validation: `utils.ValidateRequest()` → log failures at **Warn** (see missing fields) → `utils.HandleError()`
- Errors: `utils.HandleError()` for all service errors
- Check affected rows (0=not found), fetch updated entity
- Return 200 with specific entity name
