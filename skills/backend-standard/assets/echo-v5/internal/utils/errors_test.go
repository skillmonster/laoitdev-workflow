package utils

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"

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

// A handler returns the bind error as it is, so that a body that is too large or of another type keeps
// its own status. An empty body binds nothing and is not an error: validation catches it.
func TestBindBodyStatus(t *testing.T) {
	app := echo.New()
	app.HTTPErrorHandler = ErrorHandler
	app.Use(echomw.BodyLimit(20))
	app.POST("/", func(c *echo.Context) error {
		if err := echo.BindBody(c, &struct{ Name string }{}); err != nil {
			return err
		}
		return c.NoContent(204)
	})
	for name, tc := range map[string]struct {
		body, ctype string
		chunked     bool
		status      int
	}{
		"ok":                {`{"name":"a"}`, "application/json", false, 204},
		"malformed":         {`{bad`, "application/json", false, 400},
		"wrong type":        {`{"name":1}`, "application/json", false, 400},
		"too large":         {strings.Repeat("x", 21), "application/json", false, 413},
		"too large chunked": {`"` + strings.Repeat("x", 30) + `"`, "application/json", true, 413},
		"other media type":  {`name=a`, "text/plain", false, 415},
		"empty":             {"", "application/json", false, 204},
	} {
		req := httptest.NewRequest("POST", "/", io.Reader(strings.NewReader(tc.body)))
		req.Header.Set("Content-Type", tc.ctype)
		if tc.chunked {
			req.ContentLength = -1
		}
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		if rec.Code != tc.status {
			t.Errorf("%s: %d %s, want %d", name, rec.Code, rec.Body, tc.status)
		}
	}
}
