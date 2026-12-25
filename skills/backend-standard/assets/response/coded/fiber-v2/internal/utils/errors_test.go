package utils

import (
	"errors"
	"io"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gofiber/fiber/v2"

	apperr "{module}/internal/errors"
)

// Every failure has the one body shape, and neither decoder detail nor an internal text gets out.
func TestErrorHandler(t *testing.T) {
	app := fiber.New(fiber.Config{ErrorHandler: ErrorHandler, BodyLimit: 1024})
	app.Get("/typed", func(*fiber.Ctx) error {
		return apperr.New(apperr.TooManyLogins).WithDetail("Try again in %d minutes.", 5)
	})
	app.Get("/raw", func(*fiber.Ctx) error { return errors.New("secret table users") })
	app.Get("/framework", func(*fiber.Ctx) error { return fiber.NewError(503, "dial tcp 10.0.0.5") })
	app.Get("/field", func(*fiber.Ctx) error { _, err := PathID("x", 9); return err })
	app.Post("/bind", func(c *fiber.Ctx) error {
		if err := c.BodyParser(&struct{ ID int }{}); err != nil {
			return apperr.New(apperr.BadRequest)
		}
		return nil
	})
	for _, tc := range []struct {
		method, path, body string
		status             int
		want               string
	}{
		{"GET", "/typed", "", 429, `{"code":"4290001","message":"TOO_MANY_LOGINS","detail":"Try again in 5 minutes."}`},
		{"GET", "/raw", "", 500, `{"code":"5000000","message":"INTERNAL_ERROR","detail":"Something went wrong. Try again later."}`},
		{"GET", "/framework", "", 503, `{"code":"5030000","message":"SERVICE_UNAVAILABLE","detail":"Service Unavailable."}`},
		{"GET", "/field", "", 422, `{"code":"4220000","message":"VALIDATION_FAILED","detail":"Some fields are not valid.","errors":[{"field":"id","tag":"id","message":"id must be a positive integer"}]}`},
		{"POST", "/bind", "{bad", 400, `{"code":"4000000","message":"BAD_REQUEST","detail":"The request could not be read."}`},
		{"GET", "/none", "", 404, `{"code":"4040000","message":"NOT_FOUND","detail":"There is nothing at this address."}`},
		{"DELETE", "/typed", "", 405, `{"code":"4050000","message":"METHOD_NOT_ALLOWED","detail":"This action is not available here."}`},
	} {
		req := httptest.NewRequest(tc.method, tc.path, strings.NewReader(tc.body))
		req.Header.Set("Content-Type", "application/json")
		res, err := app.Test(req)
		if err != nil {
			t.Fatal(err)
		}
		got, _ := io.ReadAll(res.Body)
		if res.StatusCode != tc.status || string(got) != tc.want {
			t.Errorf("%s %s: %d %s, want %d %s", tc.method, tc.path, res.StatusCode, got, tc.status, tc.want)
		}
	}
}
