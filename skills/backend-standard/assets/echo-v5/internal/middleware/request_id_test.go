package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/google/uuid"
	"github.com/labstack/echo/v5"
)

func TestRequestID(t *testing.T) {
	app := echo.New()
	app.Use(RequestID())
	const good = "7f3a1c52-0b1e-4c55-9d43-2f1f0c9a7e11"
	for in, keep := range map[string]bool{good: true, "": false, "abc": false, "'; DROP TABLE users; -- padded to 36": false} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set(echo.HeaderXRequestID, in)
		rec := httptest.NewRecorder()
		app.ServeHTTP(rec, req)
		got := rec.Header().Get(echo.HeaderXRequestID)
		if (got == in) != keep || uuid.Validate(got) != nil {
			t.Errorf("in %q: got %q, keep %v", in, got, keep)
		}
	}
}
