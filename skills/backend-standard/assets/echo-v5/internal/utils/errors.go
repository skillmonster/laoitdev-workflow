package utils

import (
	"errors"
	"net/http"

	"github.com/labstack/echo/v5"
	"go.uber.org/zap"

	apperr "{module}/internal/errors"
)

// errorBody is the one error shape for every failure (backend-error-validation).
type errorBody struct {
	Message string              `json:"message"`
	Code    string              `json:"code"`
	Errors  []apperr.FieldError `json:"errors,omitempty"`
}

// ErrorHandler is the app's single echo.HTTPErrorHandler. A typed error maps itself; one of Echo's
// own (the router's 404 and 405, a body-limit 413, a failed bind) keeps its status and gets the same
// body shape with the standard status text, because its own text can carry decoder detail; anything
// else is a generic 500 and its text never reaches the client.
func ErrorHandler(c *echo.Context, err error) {
	if res, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && res.Committed {
		return // the response is already out
	}
	status := StatusOf(err)
	body := errorBody{Message: "internal server error", Code: apperr.CodeInternal}

	var ae *apperr.Error
	switch {
	case errors.As(err, &ae):
		body.Message, body.Code, body.Errors = ae.Error(), ae.Code(), ae.Fields
	case status == http.StatusBadRequest:
		body.Message, body.Code = "invalid request", apperr.CodeBadRequest
	case status < 500:
		body.Message, body.Code = http.StatusText(status), codeOfStatus(status)
	}
	// Headers set for the success answer (a download, a compressed body) do not fit the error body.
	for _, h := range []string{echo.HeaderContentDisposition, echo.HeaderContentEncoding, echo.HeaderContentLength} {
		c.Response().Header().Del(h)
	}
	if c.Request().Method == http.MethodHead {
		err = c.NoContent(status)
	} else {
		err = c.JSON(status, body)
	}
	if err != nil {
		Logger(c.Request().Context()).Warn("error response not written", zap.String("event", "http.write"), ErrField(err))
	}
}

// HandleError is the handler's one exit for a service error: `return utils.HandleError(c, err)`.
// It writes nothing and does not log: it hands the error back so the chain returns it to
// ErrorHandler (the one body writer), and the request logger records it as `err` on the request
// line. The service already logged the detail.
func HandleError(_ *echo.Context, err error) error {
	return err
}

func codeOfStatus(status int) string {
	switch status {
	case http.StatusUnauthorized:
		return apperr.CodeUnauthorized
	case http.StatusForbidden:
		return apperr.CodeForbidden
	case http.StatusNotFound:
		return apperr.CodeNotFound
	case http.StatusConflict:
		return apperr.CodeConflict
	case http.StatusUnprocessableEntity:
		return apperr.CodeValidationFailed
	}
	return apperr.CodeBadRequest // other 4xx the framework raises (405, 413, ...)
}
