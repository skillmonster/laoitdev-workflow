package utils

import (
	"errors"

	"github.com/gofiber/fiber/v2"

	apperr "{module}/internal/errors"
)

// errorBody is the one error shape for every failure (backend-error-validation).
type errorBody struct {
	Code    string              `json:"code"`
	Message string              `json:"message"`
	Detail  string              `json:"detail"`
	Errors  []apperr.FieldError `json:"errors,omitempty"`
}

// bodyOf is the answer for any error. A typed error describes itself; one of the framework's own (404,
// 405, 413, a failed bind) becomes the common code of its status, because its text can carry decoder
// detail; anything else is a 500 and its text never reaches the client.
func bodyOf(err error) errorBody {
	var ae *apperr.Error
	if !errors.As(err, &ae) {
		ae = apperr.OfStatus(StatusOf(err))
	}
	return errorBody{Code: ae.Code(), Message: ae.Name(), Detail: ae.Detail(), Errors: ae.Fields}
}

// ErrorHandler is the app's single fiber.ErrorHandler (set in fiber.Config).
func ErrorHandler(c *fiber.Ctx, err error) error {
	return c.Status(StatusOf(err)).JSON(bodyOf(err))
}

// HandleError is the handler's one exit for a service error: `return utils.HandleError(c, err)`.
// It writes nothing and does not log: it hands the error back so the chain returns it to
// ErrorHandler (the one body writer), and the request logger records it as `err` on the request
// line. The service already logged the detail.
func HandleError(_ *fiber.Ctx, err error) error {
	return err
}
