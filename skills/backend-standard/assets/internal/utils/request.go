package utils

import (
	"encoding/json"
	"strconv"

	apperr "{module}/internal/errors"
)

// Optional tells a JSON key that is absent from one that is null or has a value (a plain pointer
// cannot); PATCH and partial PUT bodies need it (backend-request-response). A wrong-typed value
// makes UnmarshalJSON fail, which the body binder answers with 400.
type Optional[T any] struct {
	Set   bool // key present in the JSON
	Null  bool // key present with null
	Value T
}

func (o *Optional[T]) UnmarshalJSON(b []byte) error {
	o.Set = true
	if string(b) == "null" {
		o.Null = true
		return nil
	}
	return json.Unmarshal(b, &o.Value)
}

// IsSet reports whether the key was in the JSON (null counts).
func (o Optional[T]) IsSet() bool { return o.Set }

// Ptr is the value as a pointer: nil when the key was absent or null.
func (o Optional[T]) Ptr() *T {
	if !o.Set || o.Null {
		return nil
	}
	v := o.Value
	return &v
}

// PathID parses a path id: a canonical positive decimal no larger than max (the column's upper
// bound, math.MaxInt32 for an INT key). "+7", "007" and " 7" are not canonical. Anything else is a
// 422 on field "id". Never write a per-entity copy of this.
func PathID(raw string, max int) (int, error) {
	id, err := strconv.Atoi(raw)
	if err != nil || id < 1 || id > max || strconv.Itoa(id) != raw {
		return 0, apperr.NewValidationError(apperr.FieldError{Field: "id", Tag: "id", Message: "id must be a positive integer"})
	}
	return id, nil
}
