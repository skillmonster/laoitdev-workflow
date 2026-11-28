package utils

import (
	"fmt"
	"math"
	"strconv"

	"github.com/gofiber/fiber/v3"

	apperr "{module}/internal/errors"
)

const (
	DefaultPage     = 1
	DefaultPageSize = 20
	MaxPageSize     = 100
)

// PageMeta is the pagination block returned alongside a list (camelCase keys, as
// backend-request-response prescribes for JSON).
type PageMeta struct {
	Total      int `json:"total"`
	Page       int `json:"page"`
	PageSize   int `json:"pageSize"`
	TotalPages int `json:"totalPages"`
}

// ParsePagination reads page/page_size from the query. An absent key takes the default; a present
// value that is empty, not an integer, or out of range (page above MaxInt32/page_size included) is
// a 422 on that field, never replaced by the default and never clamped (backend-request-response).
// The handler returns the error as is: `page, pageSize, err := utils.ParsePagination(c)`.
func ParsePagination(c fiber.Ctx) (page, pageSize int, err error) {
	page, err = queryInt(c, "page", DefaultPage)
	if err != nil {
		return 0, 0, err
	}
	pageSize, err = queryInt(c, "page_size", DefaultPageSize)
	if err != nil {
		return 0, 0, err
	}
	if page < 1 {
		return 0, 0, paginationError("page", "min", "page must be at least 1")
	}
	if pageSize < 1 || pageSize > MaxPageSize {
		return 0, 0, paginationError("page_size", "range", fmt.Sprintf("page_size must be between 1 and %d", MaxPageSize))
	}
	if page > math.MaxInt32/pageSize { // keeps (page-1)*pageSize inside an int32 offset
		return 0, 0, paginationError("page", "max", fmt.Sprintf("page must be at most %d for page_size %d", math.MaxInt32/pageSize, pageSize))
	}
	return page, pageSize, nil
}

// queryInt is def when the key is absent. fiber.Query[int] would also fall back to def on a value
// that does not parse, which hides a bad request.
func queryInt(c fiber.Ctx, key string, def int) (int, error) {
	if !c.RequestCtx().QueryArgs().Has(key) {
		return def, nil
	}
	n, err := strconv.Atoi(c.Query(key))
	if err != nil {
		return 0, paginationError(key, "integer", key+" must be an integer")
	}
	return n, nil
}

func paginationError(field, tag, message string) error {
	return apperr.NewValidationError(apperr.FieldError{Field: field, Tag: tag, Message: message})
}

// Offset is the SQL OFFSET for a page.
func Offset(page, pageSize int) int {
	return (page - 1) * pageSize
}

// NewPageMeta builds the metadata block from the total row count.
func NewPageMeta(total, page, pageSize int) PageMeta {
	totalPages := 0
	if pageSize > 0 {
		totalPages = (total + pageSize - 1) / pageSize
	}
	return PageMeta{Total: total, Page: page, PageSize: pageSize, TotalPages: totalPages}
}
