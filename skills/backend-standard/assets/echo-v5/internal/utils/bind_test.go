package utils

import (
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/labstack/echo/v5"
	echomw "github.com/labstack/echo/v5/middleware"
)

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
