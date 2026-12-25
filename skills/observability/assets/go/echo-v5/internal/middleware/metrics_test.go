package middleware

import (
	"net/http/httptest"
	"testing"

	"github.com/labstack/echo/v5"
	"github.com/prometheus/client_golang/prometheus"
)

// The route label is the pattern, and an error the handler returns is counted under its own status
// although the error handler has not written it yet.
func TestMetricsLabels(t *testing.T) {
	reg := prometheus.NewRegistry()
	app := echo.New()
	app.Use(Metrics(reg))
	app.GET("/items/:id", func(c *echo.Context) error { return c.NoContent(204) })
	app.POST("/items/:id", func(c *echo.Context) error { return echo.ErrForbidden })
	for _, method := range []string{"GET", "POST"} {
		app.ServeHTTP(httptest.NewRecorder(), httptest.NewRequest(method, "/items/7", nil))
	}
	families, err := reg.Gather()
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, m := range families[0].GetMetric() {
		for _, l := range m.GetLabel() {
			got[l.GetValue()] = true
		}
	}
	for _, want := range []string{"GET", "POST", "/items/:id", "204", "403"} {
		if !got[want] {
			t.Errorf("label %q missing, have %v", want, got)
		}
	}
	if got["/items/7"] {
		t.Error("the resolved URL is a label")
	}
}
