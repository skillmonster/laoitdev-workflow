# GET by ID Example - User with Nested Objects

Complete example: GET by ID with required (Position) and optional (Department) nested objects.

## Models

```go
// Nested models - db tags not needed here (used for intermediate scanning)
type Position struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type Department struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

// Main model with db tags for database scanning
type User struct {
    ID          int         `json:"id" db:"id"`
    Username    string      `json:"username" db:"username"`
    Email       string      `json:"email" db:"email"`
    FullName    string      `json:"full_name" db:"full_name"`
    Position    Position    `json:"position"`              // Required - value type
    Department  *Department `json:"department,omitempty"`  // Optional - pointer type
    Role        string      `json:"role" db:"role"`
    Status      string      `json:"status" db:"status"`
    CreatedAt   time.Time   `json:"created_at" db:"created_at"`
}
```

## Constants

```go
const (
    UserRoleAdmin  = "admin"
    UserRoleUser   = "user"
    
    UserStatusActive   = "active"
    UserStatusInactive = "inactive"
)
```

## Repository

Pattern: INNER JOIN for required nested, LEFT JOIN for optional nested.

```go
func (r *UserRepository) GetByID(ctx context.Context, id int) (*models.User, error) {
    query := squirrel.Select(
        "u.id", "u.username", "u.email", "u.full_name", "u.role", "u.status", "u.created_at",
        "p.position_id", "p.position_name",      // Position fields (required)
        "d.department_id", "d.department_name",  // Department fields (optional)
    ).
        From("users u").
        InnerJoin("positions p ON u.position_id = p.position_id").      // INNER JOIN - required
        LeftJoin("departments d ON u.department_id = d.department_id"). // LEFT JOIN - optional
        Where(squirrel.Eq{"u.id": id}).
        PlaceholderFormat(squirrel.Question)

    sqlStr, args, err := query.ToSql()
    if err != nil {
        return nil, fmt.Errorf("build query: %w", err)
    }

    var user models.User
    // Step 1: Declare intermediate variables for nested object fields
    var positionID int           // Required nested - regular variable
    var positionName string
    var departmentID sql.NullInt64      // Optional nested - sql.Null* types
    var departmentName sql.NullString

    // Step 2: Scan all fields including nested into intermediate variables
    err = r.db.QueryRowContext(ctx, sqlStr, args...).Scan(
        &user.ID, &user.Username, &user.Email, &user.FullName,
        &user.Role, &user.Status, &user.CreatedAt,
        &positionID, &positionName,          // Scan required nested fields
        &departmentID, &departmentName,      // Scan optional nested fields
    )

    if err != nil {
        return nil, fmt.Errorf("query user: %w", err) // %w keeps sql.ErrNoRows for the service
    }

    // Step 3: Build required nested object (always present)
    user.Position = models.Position{
        ID:   positionID,
        Name: positionName,
    }

    // Step 4: Build optional nested object - only if Valid
    if departmentID.Valid {
        user.Department = &models.Department{
            ID:   int(departmentID.Int64),
            Name: departmentName.String,
        }
    }
    // If not Valid, user.Department remains nil (omitted from JSON)

    return &user, nil
}
```

## Service

```go
func (s *UserService) GetByID(ctx context.Context, id int) (*models.User, error) {
    user, err := s.repo.GetByID(ctx, id)
    if stderrors.Is(err, sql.ErrNoRows) { // stderrors is the standard "errors" package
        return nil, errors.EntityNotFound("User", id)
    }
    if err != nil {
        utils.Logger(ctx).Error("user fetch failed",
            zap.String("event", "user.get"),
            utils.IDField("user_id", id),
            utils.ErrField(err))
        return nil, errors.NewInternalError("failed to fetch user") // Generic message, no SQL details
    }
    return user, nil
}
```

## Handler

```go
func (h *UserHandler) GetUser(c *fiber.Ctx) error {
    id, err := utils.PathID(c.Params("id"), math.MaxInt32)
    if err != nil {
        return err // typed 422 on field id, written by ErrorHandler
    }

    user, err := h.service.GetByID(c.UserContext(), id)
    if err != nil {
        return utils.HandleError(c, err)
    }

    return utils.FlatSuccessObject(c, "User retrieved successfully", "user", user)  // Use specific entity name
}
```

## Testing

```bash
curl -H "Authorization: Bearer $TOKEN" http://localhost:8080/api/v1/users/1
```

**Response (200 OK):**
```json
{
  "message": "User retrieved successfully",
  "user": {
    "id": 1,
    "username": "john.doe",
    "position": {"id": 5, "name": "Senior Developer"},
    "department": {"id": 3, "name": "Engineering"}
  }
}
```

## Flat vs Nested Comparison

Why use nested objects with JOINs instead of flat fields:

```json
// ❌ Flat: position_id, position_name, department_id, department_name
// ✅ Nested: position: {id, name}, department: {id, name}
```

Benefits: Clear structure, better organization, single query (no N+1), follows REST best practices.

## Key Points

- **DB Tags**: Add to all main model fields for scanning
- **Errors**: `utils.HandleError()` for all service errors
- **Required nested**: value type + INNER JOIN + regular vars + always build
- **Optional nested**: pointer type + LEFT JOIN + sql.Null* + build only if Valid
- **Scanning**: Intermediate variables → scan → build nested objects
- **Performance**: Single query with JOINs (no N+1)
