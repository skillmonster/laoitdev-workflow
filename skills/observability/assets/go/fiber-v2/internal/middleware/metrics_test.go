package middleware

import (
	"net"
	"net/http"
	"strings"
	"testing"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"
)

// Fiber reuses header memory between requests on one connection; a label that still points at it
// changes later ("POST" becomes "GETT").
func TestMetricsLabelsSurviveNextRequest(t *testing.T) {
	reg := prometheus.NewRegistry()
	app := fiber.New()
	app.Use(Metrics(reg))
	app.All("/items/:id", func(c *fiber.Ctx) error { return c.SendStatus(204) })
	ln, err := net.Listen("tcp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	go func() { _ = app.Listener(ln) }()
	defer func() { _ = app.ShutdownWithTimeout(time.Second) }()

	for _, method := range []string{"POST", "GET", "DELETE", "GET"} {
		req, _ := http.NewRequest(method, "http://"+ln.Addr().String()+"/items/7", nil)
		res, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatal(err)
		}
		res.Body.Close()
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
	for _, want := range []string{"POST", "GET", "DELETE", "/items/:id", "204"} {
		if !got[want] {
			t.Errorf("label %q missing, have %v", want, got)
		}
		delete(got, want)
	}
	if len(got) > 0 {
		t.Errorf("unexpected labels: %s", strings.TrimSpace(strings.Join(keys(got), " ")))
	}
}

func keys(m map[string]bool) (out []string) {
	for k := range m {
		out = append(out, k)
	}
	return out
}
