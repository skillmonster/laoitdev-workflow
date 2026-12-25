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
	app.GET("/typed", func(*echo.Context) error { return apperr.EntityNotFound("user", 7) })
	app.GET("/raw", func(*echo.Context) error { return errors.New("secret table users") })
	app.POST("/bind", func(c *echo.Context) error { return echo.BindBody(c, &struct{ ID int }{}) })
	app.GET("/sent", func(c *echo.Context) error { _ = c.NoContent(204); return errors.New("late") })
	app.GET("/file", func(c *echo.Context) error {
		c.Response().Header().Set(echo.HeaderContentDisposition, "attachment")
		c.Response().Header().Set(echo.HeaderContentLength, "999")
		return apperr.EntityNotFound("file", 1)
	})
	app.GET("/zero", func(*echo.Context) error { return &echo.HTTPError{} })
	for _, tc := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/typed", "", 404, `{"message":"user 7 not found","code":"NOT_FOUND"}`},
		{"GET", "/raw", "", 500, `{"message":"internal server error","code":"INTERNAL_ERROR"}`},
		{"POST", "/bind", "{bad", 400, `{"message":"invalid request","code":"BAD_REQUEST"}`},
		{"GET", "/none", "", 404, `{"message":"Not Found","code":"NOT_FOUND"}`},
		{"DELETE", "/typed", "", 405, `{"message":"Method Not Allowed","code":"BAD_REQUEST"}`},
		{"GET", "/file", "", 404, `{"message":"file 1 not found","code":"NOT_FOUND"}`},
		{"GET", "/zero", "", 500, `{"message":"internal server error","code":"INTERNAL_ERROR"}`},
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
