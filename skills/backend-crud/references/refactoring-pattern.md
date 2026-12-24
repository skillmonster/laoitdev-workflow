# Service Refactoring Pattern — Reducing Field-Mapping Duplication

When `Create` and `BatchCreate` (or several create variants) build the same map of columns, the
field-mapping logic gets copy-pasted and drifts. Extract small helpers so the mapping is defined
once and reused. The example below uses a generic `Product` entity.

## Helper functions

```go
// Base map with common defaults every row gets.
func (s *ProductService) buildBaseMap(userID int, now string) map[string]interface{} {
    return map[string]interface{}{
        "status":     ProductStatusActive,
        "created_at": now,
        "created_by": userID,
    }
}

// Set an optional string field only when present.
func (s *ProductService) setOptional(data map[string]interface{}, key string, value *string) {
    if value != nil {
        data[key] = *value
    }
}

// Set an optional int field only when present.
func (s *ProductService) setOptionalInt(data map[string]interface{}, key string, value *int) {
    if value != nil {
        data[key] = *value
    }
}

// Shared fields common to create and batch-create.
func (s *ProductService) applyCommonFields(data map[string]interface{}, categoryID int, brandID *int) {
    data["category_id"] = categoryID
    s.setOptionalInt(data, "brand_id", brandID)
}

// Fields specific to a single item.
func (s *ProductService) applyItemFields(data map[string]interface{}, name string, sku, detail *string, price float64) {
    data["name"] = name
    data["price"] = price
    s.setOptional(data, "sku", sku)
    s.setOptional(data, "detail", detail)
}
```

## Usage in Create

```go
func (s *ProductService) Create(ctx context.Context, req *models.CreateProductRequest, userID int) (*models.Product, error) {
    now := time.Now().Format("2006-01-02 15:04:05")

    data := s.buildBaseMap(userID, now)
    s.applyCommonFields(data, req.CategoryID, req.BrandID)
    s.applyItemFields(data, req.Name, req.SKU, req.Detail, req.Price)

    id, err := s.repo.Create(ctx, data)
    if err != nil {
        utils.Logger(ctx).Error("product create failed", zap.String("event", "product.create"), utils.ErrField(err))
        return nil, errors.NewInternalError("failed to create product")
    }
    return s.repo.GetByID(ctx, id)
}
```

## Usage in BatchCreate

```go
func (s *ProductService) BatchCreate(ctx context.Context, req *models.BatchCreateProductRequest, userID int) (int, error) {
    now := time.Now().Format("2006-01-02 15:04:05")
    rows := make([]map[string]interface{}, 0, len(req.Items))

    for _, item := range req.Items {
        data := s.buildBaseMap(userID, now)
        s.applyCommonFields(data, req.CategoryID, req.BrandID) // shared across the batch
        s.applyItemFields(data, item.Name, item.SKU, item.Detail, item.Price)
        rows = append(rows, data)
    }

    if err := s.repo.BatchCreate(ctx, rows); err != nil {
        utils.Logger(ctx).Error("product batch create failed", zap.String("event", "product.batch_create"), utils.ErrField(err))
        return 0, errors.NewInternalError("failed to create products")
    }
    return len(rows), nil
}
```

## Why

- **DRY** — the column mapping lives in one place; a new field is added once.
- **Consistency** — create and batch-create can't drift apart.
- **Readability** — each method reads as base → common → item, three clear steps.
- **Testability** — the helpers are pure enough to test on their own.

Note the error handling: the raw error is logged with detail, and a **generic typed error** is
returned to the caller — never `%w`-wrapped SQL. See **backend-error-validation**.
