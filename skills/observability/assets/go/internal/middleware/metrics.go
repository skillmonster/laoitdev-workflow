package middleware

import (
	"strconv"
	"strings"
	"time"

	"github.com/gofiber/fiber/v2"
	"github.com/prometheus/client_golang/prometheus"

	"{module}/internal/utils"
)

// Metrics records one histogram (OpenTelemetry name and buckets) from which rate, error ratio and
// percentiles are all computed. Labels are bounded: the route pattern, never the URL or an id.
// Register it after RequestLogger. Serve /metrics on its own internal port, never on this app.
func Metrics(reg prometheus.Registerer) fiber.Handler {
	duration := prometheus.NewHistogramVec(prometheus.HistogramOpts{
		Name:    "http_server_request_duration_seconds",
		Help:    "Duration of HTTP server requests.",
		Buckets: []float64{0.005, 0.01, 0.025, 0.05, 0.075, 0.1, 0.25, 0.5, 0.75, 1, 2.5, 5, 7.5, 10},
	}, []string{"http_request_method", "http_route", "http_response_status_code"})
	reg.MustRegister(duration)
	return func(c *fiber.Ctx) error {
		if c.Path() == "/health" {
			return c.Next()
		}
		start := time.Now()
		err := c.Next()
		status := c.Response().StatusCode()
		if err != nil {
			status = utils.StatusOf(err)
		}
		// Clone: the method can point into header memory that Fiber reuses for the next request.
		duration.WithLabelValues(strings.Clone(c.Method()), c.Route().Path, strconv.Itoa(status)).Observe(time.Since(start).Seconds())
		return err
	}
}
