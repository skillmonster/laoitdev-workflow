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

// ErrorHandler is the app's single echo.HTTPErrorHandler.
func ErrorHandler(c *echo.Context, err error) {
	if res, unwrapErr := echo.UnwrapResponse(c.Response()); unwrapErr == nil && res.Committed {
		return // the response is already out
	}
	status, body := StatusOf(err), bodyOf(err)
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
