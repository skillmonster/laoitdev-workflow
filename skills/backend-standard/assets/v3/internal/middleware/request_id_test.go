package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/gofiber/fiber/v3"
	"github.com/google/uuid"
)

func TestRequestID(t *testing.T) {
	app := fiber.New()
	app.Use(RequestID())
	const good = "7f3a1c52-0b1e-4c55-9d43-2f1f0c9a7e11"
	for in, keep := range map[string]bool{good: true, "": false, "abc": false, "'; DROP TABLE users; -- padded to 36": false} {
		req := httptest.NewRequest("GET", "/", nil)
		req.Header.Set(fiber.HeaderXRequestID, in)
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		got := res.Header.Get(fiber.HeaderXRequestID)
		if (got == in) != keep || uuid.Validate(got) != nil {
			t.Errorf("in %q: got %q, keep %v", in, got, keep)
		}
	}
}
