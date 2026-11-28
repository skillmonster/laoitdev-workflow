package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/go-playground/validator/v10"

	apperr "{module}/internal/errors"
)

// NewValidator builds the shared validator, constructed once in main and injected into handlers.
// errors[].field is the name the client sent: the json, query or uri tag, in that order. Register
// project rules here (RegisterValidation), never a per-handler check.
func NewValidator() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(fieldName)
	// An Optional[string] is validated as its *string: nil (absent or null) is skipped by omitempty,
	// a value goes through the shape tags. Register the same line for each Optional[T] the DTOs use.
	v.RegisterCustomTypeFunc(func(rv reflect.Value) any { return rv.Interface().(Optional[string]).Ptr() }, Optional[string]{})
	return v
}

// ValidateRequest checks a bound DTO against its validate tags and returns a typed 422 with one
// entry per offending field. Business rules stay in the service.
func ValidateRequest(v *validator.Validate, req any) error {
	err := v.Struct(req)
	if err == nil {
		return nil
	}
	var verrs validator.ValidationErrors
	if !errors.As(err, &verrs) { // a bad DTO or a non-struct: a programming error, not the client's
		return apperr.NewInternalError("internal server error")
	}
	fields := make([]apperr.FieldError, 0, len(verrs))
	for _, fe := range verrs {
		fields = append(fields, apperr.FieldError{Field: fe.Field(), Tag: fe.Tag(), Message: fieldMessage(fe)})
	}
	return apperr.NewValidationError(fields...)
}

// fieldName is the name the client sent: the json, query or uri tag, in that order.
func fieldName(f reflect.StructField) string {
	for _, key := range []string{"json", "query", "uri"} {
		if name, _, _ := strings.Cut(f.Tag.Get(key), ","); name != "" && name != "-" {
			return name
		}
	}
	return f.Name
}

func fieldMessage(fe validator.FieldError) string {
	switch fe.Tag() {
	case "required":
		return fe.Field() + " is required"
	case "min":
		return fmt.Sprintf("%s must be at least %s", fe.Field(), fe.Param())
	case "max":
		return fmt.Sprintf("%s must be at most %s", fe.Field(), fe.Param())
	case "email":
		return fe.Field() + " must be a valid email address"
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fe.Field(), fe.Param())
	}
	return fe.Field() + " is invalid"
}
