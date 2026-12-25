package utils

import (
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"

	apperr "{module}/internal/errors"
)

// Every failure has the one body shape, and neither decoder detail nor an internal text gets out.
func TestErrorHandler(t *testing.T) {
	app := echo.New()
	app.HTTPErrorHandler = ErrorHandler
	app.GET("/typed", func(*echo.Context) error {
		return apperr.New(apperr.TooManyLogins).WithDetail("Try again in %d minutes.", 5)
	})
	app.GET("/raw", func(*echo.Context) error { return errors.New("secret table users") })
	app.POST("/bind", func(c *echo.Context) error { return echo.BindBody(c, &struct{ ID int }{}) })
	app.GET("/sent", func(c *echo.Context) error { _ = c.NoContent(204); return errors.New("late") })
	app.GET("/file", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentDisposition, "attachment")
		c.Response().Header().Set(echo.HeaderContentLength, "999")
		return apperr.New(apperr.NotFound)
	})
	app.GET("/zero", func(*echo.Context) error { return &echo.HTTPError{} })
	for _, tc := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/typed", "", 429, `{"code":"4290001","message":"TOO_MANY_LOGINS","detail":"Try again in 5 minutes."}`},
		{"GET", "/raw", "", 500, `{"code":"5000000","message":"INTERNAL_ERROR","detail":"Something went wrong. Try again later."}`},
		{"POST", "/bind", "{bad", 400, `{"code":"4000000","message":"BAD_REQUEST","detail":"The request could not be read."}`},
		{"GET", "/none", "", 404, `{"code":"4040000","message":"NOT_FOUND","detail":"There is nothing at this address."}`},
		{"DELETE", "/typed", "", 405, `{"code":"4050000","message":"METHOD_NOT_ALLOWED","detail":"This action is not available here."}`},
		{"GET", "/file", "", 404, `{"code":"4040000","message":"NOT_FOUND","detail":"There is nothing at this address."}`},
		{"GET", "/zero", "", 500, `{"code":"5000000","message":"INTERNAL_ERROR","detail":"Something went wrong. Try again later."}`},
		{"GET", "/sent", "", 204, ""},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if got := strings.TrimSpace(rec.Body.String()); rec.Code != tc.status || got != tc.want {
			t.Errorf("%s %s: %d %s, want %d %s", tc.method, tc.path, rec.Code, got, tc.status, tc.want)
		}
		if h := rec.Header(); h.Get(echo.HeaderContentDisposition) != "" || h.Get(echo.HeaderContentLength) == "999" {
			t.Errorf("%s: headers of the success answer left: %v", tc.path, h)
		}
	}
}
