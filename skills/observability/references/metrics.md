# Metrics: Go API to Prometheus

1. Copy `assets/go/<framework>/internal/middleware/metrics.go` and replace `{module}`; `<framework>` is `fiber-v2`,
   `fiber-v3` or `echo-v5`, the name `backend-standard` reads from `go.mod`. `go get github.com/prometheus/client_golang`.
2. In `main.go`, register it after the request logger:

```go
app.Use(middleware.RequestLogger(logger))
app.Use(middleware.Metrics(prometheus.DefaultRegisterer))
app.Use(middleware.Recover())
```

3. Serve `/metrics` on its own port, before the server starts. Never on the public app: it lists every route and its traffic.

```go
go func() {
	mux := http.NewServeMux()
	mux.Handle("/metrics", promhttp.Handler())
	srv := &http.Server{Addr: ":9464", Handler: mux, ReadHeaderTimeout: 5 * time.Second}
	if err := srv.ListenAndServe(); err != nil { // the API keeps running without metrics
		logger.Error("metrics server stopped", zap.String("event", "metrics.run"), utils.ErrField(err))
	}
}()
```

4. Join the service to the external Docker network `observability`, and do not publish port 9464.
5. In the stack: `COMPOSE_PROFILES=metrics`, and one file `prometheus/targets/<project>.yml` (see `example.yml.sample`) with
   the same `service` and `env` as the logs. Prometheus picks it up without a restart.

The default registry also exports Go runtime and process metrics (memory, goroutines, open files).

## Queries

```promql
# requests per second
sum by (service) (rate(http_server_request_duration_seconds_count{env="prod"}[5m]))

# error ratio
sum by (service) (rate(http_server_request_duration_seconds_count{env="prod", http_response_status_code=~"5.."}[5m]))
  / sum by (service) (rate(http_server_request_duration_seconds_count{env="prod"}[5m]))

# p95 per route, in seconds
histogram_quantile(0.95, sum by (le, service, http_route) (rate(http_server_request_duration_seconds_bucket{env="prod"}[5m])))
```
