# POST/Create Example - User

Create user with required and optional fields.

## Request DTO

```go
type CreateUserRequest struct {
    Username    string  `json:"username" validate:"required,min=3,max=50"`
    Email       string  `json:"email" validate:"required,email"`
    FullName    string  `json:"full_name" validate:"required,min=2,max=100"`
    Password    string  `json:"password" validate:"required,min=8,max=72"` // bcrypt reads at most 72 bytes
    PhoneNumber *string `json:"phone_number" validate:"omitempty,min=8,max=20"` // Optional - pointer
    Avatar      *string `json:"avatar" validate:"omitempty,url"`                // Optional - pointer
    Role        string  `json:"role" validate:"required,oneof=admin user"`

    PasswordHash string `json:"-"` // set by the service, never read from the client
}
```

## Repository

```go
func (r *UserRepository) Create(ctx context.Context, req *models.CreateUserRequest) (int, error) {
    query := squirrel.Insert("users").
        Columns("username", "email", "full_name", "password_hash", "phone_number", "avatar", "role", "status").
        Values(req.Username, req.Email, req.FullName, req.PasswordHash, req.PhoneNumber, req.Avatar, req.Role, UserStatusActive).
        PlaceholderFormat(squirrel.Question)

    sqlStr, args, _ := query.ToSql()
    result, err := r.db.ExecContext(ctx, sqlStr, args...)
    if err != nil {
        return 0, fmt.Errorf("create user: %w", err)
    }

    id, _ := result.LastInsertId()
    return int(id), nil
}

func (r *UserRepository) GetByEmail(ctx context.Context, email string) (*models.User, error) {
    // Check if email exists
    query := squirrel.Select("id").From("users").Where(squirrel.Eq{"email": email}).PlaceholderFormat(squirrel.Question)
    sqlStr, args, _ := query.ToSql()
    
    var id int
    err := r.db.QueryRowContext(ctx, sqlStr, args...).Scan(&id)
    if err == sql.ErrNoRows {
        return nil, nil  // Not found
    }
    return &models.User{ID: id}, err
}
```

## Service

```go
func (s *UserService) Create(ctx context.Context, req *models.CreateUserRequest) (*models.User, error) {
    // Check duplicate email
    existing, err := s.repo.GetByEmail(ctx, req.Email)
    if err != nil {
        utils.Logger(ctx).Error("user create failed",
            zap.String("event", "user.create"),
            zap.String("step", "check_email"),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to check email") // Generic message, no SQL details
    }
    if existing != nil {
        return nil, errors.EntityExists("User", "email") // 409
    }

    // Hash password
    hashedPassword, err := bcrypt.GenerateFromPassword([]byte(req.Password), bcrypt.DefaultCost)
    if err != nil { // more than 72 bytes: max=72 counts characters, and a Lao one is 3 bytes
        return nil, errors.NewBusinessError("password is too long")
    }
    req.PasswordHash = string(hashedPassword)

    // Create user
    userID, err := s.repo.Create(ctx, req)
    if err != nil {
        utils.Logger(ctx).Error("user create failed",
            zap.String("event", "user.create"),
            zap.String("step", "insert"),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to create user") // Generic message, no SQL details
    }

    // Fetch created user
    user, err := s.repo.GetByID(ctx, userID)
    if err != nil {
        utils.Logger(ctx).Error("user create failed",
            zap.String("event", "user.create"),
            zap.String("step", "fetch_created"),
            utils.IDField("user_id", userID),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to fetch user") // Generic message, no SQL details
    }
    return user, nil
}
```

## Handler

```go
func (h *UserHandler) CreateUser(c *fiber.Ctx) error {
    var req models.CreateUserRequest
    if err := c.BodyParser(&req); err != nil {
        return errors.NewBusinessError("invalid request body") // 400: malformed JSON, written by ErrorHandler
    }

    if err := utils.ValidateRequest(h.validate, &req); err != nil {
        return utils.HandleError(c, err) // 422; the request line logs it
    }

    user, err := h.service.Create(c.UserContext(), &req)
    if err != nil {
        return utils.HandleError(c, err)
    }

    return utils.FlatSuccessCreated(c, "User created successfully", "user", user)  // Use specific entity name
}
```

## Testing

```bash
curl -X POST -H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json" \
  -d '{"username":"jane.doe","email":"jane@example.com","full_name":"Jane Doe","password":"SecurePass123","role":"user"}' \
  http://localhost:8080/api/v1/users
```

**Response (201 Created):**
```json
{
  "message": "User created successfully",
  "user": {
    "id": 2,
    "username": "jane.doe",
    "email": "jane@example.com",
    "full_name": "Jane Doe",
    "phone_number": null,
    "avatar": null,
    "role": "user",
    "status": "active"
  }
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

- Required=values, Optional=pointers with `omitempty`
- Validation: `utils.ValidateRequest()` → `utils.HandleError()` (returns 422 with field errors; the request line logs it)
- Errors: `utils.HandleError()` for all service errors
- Check duplicates before create (409 if exists)
- Return 201 with specific entity name
