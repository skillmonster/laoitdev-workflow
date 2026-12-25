package handlers_test

import (
	"bytes"
	"io"
	"mime/multipart"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"{module}/internal/handlers"
	"{module}/internal/middleware"
	"{module}/internal/service"
	"{module}/internal/utils"
)

// The same requests get the same answers on every framework.
func TestUserAndUploadHandlers(t *testing.T) {
	token, _, _ := utils.GenerateToken(3, "user", secret, time.Hour)
	v := utils.NewValidator()
	users := newServer(middleware.Auth(secret), nil, handlers.NewUserHandler(&service.UserService{}, v).Register)
	uploads := newServer(middleware.Auth(secret), nil, handlers.NewUploadHandler(&service.UploadService{}, v).Register)
	form := func(fields ...string) (string, string) {
		var b bytes.Buffer
		w := multipart.NewWriter(&b)
		for _, f := range fields {
			if f == "file" {
				p, _ := w.CreateFormFile("file", "a.pdf")
				_, _ = p.Write([]byte("x"))
				continue
			}
			_ = w.WriteField(f, "contract")
		}
		_ = w.Close()
		return b.String(), w.FormDataContentType()
	}
	full, fullType := form("file", "document_type")
	empty, emptyType := form("description")
	js := "application/json"
	for _, tc := range []struct {
		name, method, path, body, ctype string
		status                          int
		want                            string
	}{
		{"create", "POST", "/users", `{"username":"jane"}`, js, 201, `"username":"jane"`},
		{"malformed body", "POST", "/users", `{bad`, js, 400, `"code":"BAD_REQUEST"`},
		{"invalid field", "POST", "/users", `{}`, js, 422, `"field":"username"`},
		{"role from the query is not bound", "POST", "/users?username=evil", `{}`, js, 422, `"field":"username"`},
		{"get", "GET", "/users/7", "", "", 200, `"id":7`},
		{"get missing", "GET", "/users/404", "", "", 404, `"code":"NOT_FOUND"`},
		{"bad id", "GET", "/users/abc", "", "", 422, `"field":"id"`},
		{"list", "GET", "/users?page=2&page_size=5&role=admin", "", "", 200, `"id":2005`},
		{"list filter", "GET", "/users?role=admin", "", "", 200, `"role":"admin"`},
		{"list unknown status", "GET", "/users?status=bogus", "", "", 422, `"field":"status"`},
		{"list broken text", "GET", "/users?search=%ff", "", "", 422, `"field":"search"`},
		{"NUL in a body", "POST", "/users", `{"username":"a\u0000bc"}`, js, 422, `"field":"username"`},
		{"page size only through ParsePagination", "GET", "/users?PageSize=9999&page_size=5", "", "", 200, `"id":1005`},
		{"list bad page", "GET", "/users?page=abc", "", "", 422, `"field":"page"`},
		{"the URL id wins over the body id", "PUT", "/users/7", `{"id":99,"full_name":"Jane"}`, js, 200, `"id":7`},
		{"delete", "DELETE", "/users/7", "", "", 200, `deleted`},
		{"upload", "POST", "/upload/temp", full, fullType, 200, `"file_name":"a.pdf"`},
		{"upload without its fields", "POST", "/upload/temp", empty, emptyType, 422, `"field":"document_type"`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			send := users
			if strings.HasPrefix(tc.path, "/upload") {
				send = uploads
			}
			req := httptest.NewRequest(tc.method, "/api/v1"+tc.path, strings.NewReader(tc.body))
			req.Header.Set("Authorization", "Bearer "+token)
			if tc.ctype != "" {
				req.Header.Set("Content-Type", tc.ctype)
			}
			res, err := send(req)
			if err != nil {
				t.Fatal(err)
			}
			raw, _ := io.ReadAll(res.Body)
			if res.StatusCode != tc.status || !strings.Contains(string(raw), tc.want) {
				t.Fatalf("%d %s, want %d with %s", res.StatusCode, raw, tc.status, tc.want)
			}
		})
	}
}
