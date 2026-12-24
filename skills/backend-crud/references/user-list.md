# GET List Example - User with Nested Objects

Complete example: GET list with pagination, filters, and nested objects.

## Models

```go
type Position struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type Department struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
}

type User struct {
    ID         int         `json:"id" db:"id"`
    Username   string      `json:"username" db:"username"`
    Email      string      `json:"email" db:"email"`
    FullName   string      `json:"full_name" db:"full_name"`
    Position   Position    `json:"position"`              // Required - value type
    Department *Department `json:"department,omitempty"`  // Optional - pointer type
    Role       string      `json:"role" db:"role"`
    Status     string      `json:"status" db:"status"`
    CreatedAt  time.Time   `json:"created_at" db:"created_at"`
}

type UserListFilter struct {
    Page     int
    PageSize int
    Role     string
    Status   string
    Search   string
}
```

## Repository - GET List with Nested Objects

```go
func (r *UserRepository) GetAll(ctx context.Context, filter models.UserListFilter) ([]models.User, int, error) {
    if filter.Page < 1 { filter.Page = 1 }
    if filter.PageSize < 1 { filter.PageSize = 20 }
    offset := (filter.Page - 1) * filter.PageSize

    // Base query with JOINs - used for both COUNT and SELECT
    baseQuery := squirrel.Select().
        From("users u").
        InnerJoin("positions p ON u.position_id = p.position_id").  // INNER JOIN - required
        LeftJoin("departments d ON u.department_id = d.department_id").  // LEFT JOIN - optional
        PlaceholderFormat(squirrel.Question)
    
    // Apply filters to base query
    if filter.Role != "" {
        baseQuery = baseQuery.Where(squirrel.Eq{"u.role": filter.Role})
    }
    if filter.Status != "" {
        baseQuery = baseQuery.Where(squirrel.Eq{"u.status": filter.Status})
    }
    if filter.Search != "" {
        searchPattern := "%" + filter.Search + "%"
        baseQuery = baseQuery.Where(squirrel.Or{
            squirrel.Like{"u.username": searchPattern},
            squirrel.Like{"u.email": searchPattern},
            squirrel.Like{"u.full_name": searchPattern},
        })
    }

    // COUNT query from base
    countQuery := baseQuery.Columns("COUNT(u.id)")
    countSQL, countArgs, _ := countQuery.ToSql()
    var total int
    if err := r.db.QueryRowContext(ctx, countSQL, countArgs...).Scan(&total); err != nil {
        return nil, 0, fmt.Errorf("count users: %w", err)
    }

    // Data query from base with nested object columns
    dataQuery := baseQuery.
        Columns(
            "u.id", "u.username", "u.email", "u.full_name", "u.role", "u.status", "u.created_at",
            "p.position_id", "p.position_name",      // Position (required)
            "d.department_id", "d.department_name",  // Department (optional)
        ).
        OrderBy("u.created_at DESC").
        Limit(uint64(filter.PageSize)).
        Offset(uint64(offset))

    dataSQL, dataArgs, _ := dataQuery.ToSql()
    rows, err := r.db.QueryContext(ctx, dataSQL, dataArgs...)
    if err != nil {
        return nil, 0, fmt.Errorf("query users: %w", err)
    }
    defer rows.Close()

    users := make([]models.User, 0)  // Use make() for slices
    for rows.Next() {
        var u models.User
        // Step 1: Declare intermediate variables for nested fields (in loop)
        var positionID int              // Required nested - regular variable
        var positionName string
        var departmentID sql.NullInt64      // Optional nested - sql.Null* types
        var departmentName sql.NullString

        // Step 2: Scan all fields including nested into intermediates
        if err := rows.Scan(
            &u.ID, &u.Username, &u.Email, &u.FullName, &u.Role, &u.Status, &u.CreatedAt,
            &positionID, &positionName,          // Scan required nested fields
            &departmentID, &departmentName,      // Scan optional nested fields
        ); err != nil {
            return nil, 0, fmt.Errorf("scan user: %w", err)
        }

        // Step 3: Build required nested object (always present)
        u.Position = models.Position{
            ID:   positionID,
            Name: positionName,
        }

        // Step 4: Build optional nested object - only if Valid
        if departmentID.Valid {
            u.Department = &models.Department{
                ID:   int(departmentID.Int64),
                Name: departmentName.String,
            }
        }
        // If not Valid, u.Department remains nil (omitted from JSON)

        users = append(users, u)
    }
    if err := rows.Err(); err != nil {
        return nil, 0, fmt.Errorf("read users: %w", err)
    }

    return users, total, nil
}
```

## Service

```go
func (s *UserService) List(ctx context.Context, filter models.UserListFilter) ([]models.User, int, error) {
    users, total, err := s.repo.GetAll(ctx, filter)
    if err != nil {
        utils.Logger(ctx).Error("user list failed", zap.String("event", "user.list"), utils.ErrField(err))
        return nil, 0, errors.NewInternalError("failed to fetch users") // Generic message, no SQL details
    }
    return users, total, nil
}
```

## Handler

```go
func (h *UserHandler) ListUsers(c *fiber.Ctx) error {
    page, pageSize, err := utils.ParsePagination(c)
    if err != nil {
        return err // 422 for an out-of-range page or page_size, written by the shared error handler
    }

    filter := models.UserListFilter{
        Page:     page,
        PageSize: pageSize,
        Role:     c.Query("role"),
        Status:   c.Query("status"),
        Search:   c.Query("search"),
    }

    users, total, err := h.service.List(c.UserContext(), filter)
    if err != nil {
        return utils.HandleError(c, err)
    }

    meta := utils.NewPageMeta(total, page, pageSize)

    return utils.FlatSuccess(c, "Users retrieved successfully", "users", users, meta)  // Use plural entity name
}
```

## Testing

```bash
curl -H "Authorization: Bearer $TOKEN" "http://localhost:8080/api/v1/users?role=admin&page=1&page_size=10"
```

**Response (200 OK):**
```json
{
  "message": "Users retrieved successfully",
  "users": [
    {
      "id": 1,
      "username": "john.doe",
      "position": {"id": 5, "name": "Senior Developer"},
      "department": {"id": 3, "name": "Engineering"}
    }
  ],
  "pagination": { "total": 50, "page": 1, "pageSize": 10, "totalPages": 5 }
}
```

## Key Points

- **DB Tags**: Add to all main model fields for scanning
- **Errors**: `utils.HandleError()` for all service errors
- **JOINs**: Apply to base query (used by both COUNT and SELECT)
- **Required nested**: INNER JOIN + value type + regular vars + always build in loop
- **Optional nested**: LEFT JOIN + pointer type + sql.Null* + build if Valid in loop
- **Scanning**: Declare intermediates in loop → scan → build nested → append
- **Performance**: Single query with JOINs (no N+1)
