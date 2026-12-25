package utils

import (
	"errors"

	"github.com/gofiber/fiber/v3"

	apperr "{module}/internal/errors"
)

// errorBody is the one error shape for every failure (backend-error-validation).
type errorBody struct {
	Message string              `json:"message"`
	Code    string              `json:"code"`
	Errors  []apperr.FieldError `json:"errors,omitempty"`
}

// ErrorHandler is the app's single fiber.ErrorHandler (set in fiber.Config). A typed error maps
// itself; a *fiber.Error (the router's 404 and 405, a body-limit 413) keeps its status and gets the
// same body shape; a *fiber.BindError (malformed body, query or path) is a 400 whose bind text stays
// server-side; anything else is a generic 500 and its text never reaches the client.
func ErrorHandler(c fiber.Ctx, err error) error {
	body := errorBody{Message: "internal server error", Code: apperr.CodeInternal}

	var ae *apperr.Error
	var fe *fiber.Error
	var be *fiber.BindError
	switch {
	case errors.As(err, &ae):
		body.Message, body.Code, body.Errors = ae.Error(), ae.Code(), ae.Fields
	case errors.As(err, &fe):
		body.Message, body.Code = fe.Message, codeOfStatus(fe.Code)
	case errors.As(err, &be):
		body.Message, body.Code = "invalid request", apperr.CodeBadRequest
	}
	return c.Status(StatusOf(err)).JSON(body)
}

// HandleError is the handler's one exit for a service error: `return utils.HandleError(c, err)`.
// It writes nothing and does not log: it hands the error back so the chain returns it to
// ErrorHandler (the one body writer), and the request logger records it as `err` on the request
// line. The service already logged the detail.
func HandleError(_ fiber.Ctx, err error) error {
	return err
}

func codeOfStatus(status int) string {
	switch status {
	case fiber.StatusUnauthorized:
		return apperr.CodeUnauthorized
	case fiber.StatusForbidden:
		return apperr.CodeForbidden
	case fiber.StatusNotFound:
		return apperr.CodeNotFound
	case fiber.StatusConflict:
		return apperr.CodeConflict
	case fiber.StatusUnprocessableEntity:
		return apperr.CodeValidationFailed
	}
	if status >= 500 {
		return apperr.CodeInternal
	}
	return apperr.CodeBadRequest // other 4xx the framework raises (405, 413, ...)
}
