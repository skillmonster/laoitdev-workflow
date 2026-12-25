package utils

import (
	"errors"

	"github.com/go-playground/validator/v10"

	apperr "{module}/internal/errors"
)

// ValidateAs is ValidateRequest with the 422 code of the module (SaleValidationFailed).
func ValidateAs(v *validator.Validate, req any, code apperr.Code) error {
	err := ValidateRequest(v, req)
	var ae *apperr.Error
	if errors.As(err, &ae) && ae.Status() == 422 { // anything else is a broken DTO: a 500
		return ae.WithCode(code)
	}
	return err
}
