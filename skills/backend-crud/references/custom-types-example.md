# Custom Types - Quick Reference

## Pattern

```go
type TypeName string
const (
    Value1 TypeName = "value1"
    Value2 TypeName = "value2"
)
```

## Examples

### Status Enum
```go
type Status string
const (
    Active   Status = "active"
    Inactive Status = "inactive"
    Deleted  Status = "deleted"
)
```

### Order Status
```go
type OrderStatus string
const (
    OrderDraft     OrderStatus = "draft"
    OrderPending   OrderStatus = "pending"
    OrderShipped   OrderStatus = "shipped"
    OrderCompleted OrderStatus = "completed"
)
```

### Item Status
```go
type ItemStatus string
const (
    ItemPending   ItemStatus = "pending"
    ItemApproved  ItemStatus = "approved"
    ItemCompleted ItemStatus = "completed"
    ItemRejected  ItemStatus = "rejected"
)
```

### Audit Action
```go
type AuditAction string
const (
    ActionCreate AuditAction = "create"
    ActionUpdate AuditAction = "update"
    ActionDelete AuditAction = "delete"
    ActionStatus AuditAction = "status_change"
)
```

## Usage in Models

```go
type Product struct {
    ID     int    `json:"id" db:"id"`
    Status Status `json:"status" db:"status"` // Use custom type
}

type CreateRequest struct {
    Status Status `json:"status" validate:"required,oneof=active inactive"` // Validation
}

type UpdateStatusRequest struct {
    Status OrderStatus `json:"status" validate:"required,oneof=draft pending shipped completed"`
}
```

## Usage in Repository

```go
// INSERT with custom type
query := squirrel.Insert("products").
    Columns("status").
    Values(Active). // Custom type converts to string
    PlaceholderFormat(squirrel.Question)

// UPDATE with custom type
query := squirrel.Update("orders").
    Set("order_status", OrderShipped). // Custom type converts to string
    Where(squirrel.Eq{"id": id})

// WHERE with custom type
query := squirrel.Select("*").
    From("items").
    Where(squirrel.Eq{"item_status": ItemCompleted})
```

## Usage in Service

```go
func (s *service) Create(ctx context.Context, req CreateRequest) (*Product, error) {
    // Use custom type for defaults
    product := &Product{
        Status: Active, // Type-safe constant
    }
    
    // Compare with custom type
    if product.Status == Active {
        // Business logic
    }
    
    return s.repo.Create(ctx, product)
}

func (s *service) UpdateStatus(ctx context.Context, id int, status OrderStatus) error {
    // Type-safe status parameter
    return s.repo.UpdateStatus(ctx, id, status)
}
```

## Benefits

✅ **Type Safety:** Compile-time checking  
✅ **No Hardcoding:** Centralized constants  
✅ **Autocomplete:** IDE suggestions  
✅ **Validation:** `oneof` tag with exact values  
✅ **Refactoring:** Easy to find/replace  
✅ **Documentation:** Self-documenting code

## Anti-Patterns

❌ **Don't hardcode strings:**
```go
product.Status = "active" // BAD
```

✅ **Use custom type:**
```go
product.Status = Active // GOOD
```

❌ **Don't use plain string type:**
```go
type Product struct {
    Status string // BAD - no type safety
}
```

✅ **Use custom type:**
```go
type Product struct {
    Status Status // GOOD - type-safe
}
```

## Quick Template

```go
// 1. Define custom type
type [EntityName][FieldName] string

// 2. Define constants
const (
    [EntityName][Value1] [EntityName][FieldName] = "value1"
    [EntityName][Value2] [EntityName][FieldName] = "value2"
)

// 3. Use in model
type [Entity] struct {
    [FieldName] [EntityName][FieldName] `json:"field_name" db:"field_name"`
}

// 4. Use in validation
type [Action]Request struct {
    [FieldName] [EntityName][FieldName] `json:"field_name" validate:"required,oneof=value1 value2"`
}
```
