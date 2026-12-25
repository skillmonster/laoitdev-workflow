package utils

import (
	"errors"
	"fmt"
	"reflect"
	"strconv"
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"

	apperr "{module}/internal/errors"
)

// NewValidator builds the shared validator, constructed once in main and injected into handlers.
// errors[].field is the name the client sent, taken from the binding tag (fieldName). Register
// project rules here (RegisterValidation), never a per-handler check.
func NewValidator() *validator.Validate {
	v := validator.New()
	v.RegisterTagNameFunc(fieldName)
	// max counts characters, maxbytes bytes: a Lao or Thai letter is 3 bytes, and bcrypt stops at 72 of them.
	_ = v.RegisterValidation("maxbytes", func(fl validator.FieldLevel) bool {
		n, err := strconv.Atoi(fl.Param())
		return err == nil && len(fl.Field().String()) <= n
	})
	// An Optional[string] is validated as its *string: nil (absent or null) is skipped by omitempty,
	// a value goes through the shape tags. Register the same line for each Optional[T] the DTOs use.
	v.RegisterCustomTypeFunc(func(rv reflect.Value) any { return rv.Interface().(Optional[string]).Ptr() }, Optional[string]{})
	return v
}

// ValidateRequest checks a bound DTO against its validate tags and returns a typed 422 with one
// entry per offending field. Business rules stay in the service. A string with a NUL or broken UTF-8
// is refused in every field, tag or no tag: PostgreSQL cannot store it, and the insert would be a 500.
func ValidateRequest(v *validator.Validate, req any) error {
	if field := badText(reflect.ValueOf(req), ""); field != "" {
		return apperr.NewValidationError(apperr.FieldError{Field: field, Tag: "text", Message: field + " contains characters that cannot be stored"})
	}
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

// badText is the client's name of the first string in v that is not storable text, or "".
func badText(v reflect.Value, name string) string {
	switch v.Kind() {
	case reflect.String:
		if s := v.String(); !utf8.ValidString(s) || strings.ContainsRune(s, 0) {
			return name
		}
	case reflect.Pointer, reflect.Interface:
		return badText(v.Elem(), name)
	case reflect.Slice, reflect.Array:
		if v.Type().Elem().Kind() == reflect.Uint8 { // bytes, not text
			return ""
		}
		for i := range v.Len() {
			if bad := badText(v.Index(i), name); bad != "" {
				return bad
			}
		}
	case reflect.Map:
		for it := v.MapRange(); it.Next(); {
			if badText(it.Key(), name) != "" || badText(it.Value(), name) != "" {
				return name
			}
		}
	case reflect.Struct:
		for i := range v.NumField() {
			f := v.Type().Field(i)
			if !f.IsExported() {
				continue
			}
			field := fieldName(f)
			if field == f.Name && name != "" { // no tag, like Optional.Value: the parent's name
				field = name
			}
			if bad := badText(v.Field(i), field); bad != "" {
				return bad
			}
		}
	}
	return ""
}

// fieldName is the name the client sent: the first binding tag present. The path tag is uri on Fiber
// v3, params on Fiber v2 and param on Echo.
func fieldName(f reflect.StructField) string {
	for _, key := range []string{"json", "query", "uri", "params", "param", "form"} {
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
	case "maxbytes":
		return fmt.Sprintf("%s must be at most %s bytes", fe.Field(), fe.Param())
	case "email":
		return fe.Field() + " must be a valid email address"
	case "oneof":
		return fmt.Sprintf("%s must be one of: %s", fe.Field(), fe.Param())
	}
	return fe.Field() + " is invalid"
}
