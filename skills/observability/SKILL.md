---
name: observability
description: >-
  Optional observability for LaoITdev services: ship logs to Loki, expose metrics to Prometheus, send traces to Tempo, and read all three in Grafana, with the security rules and the steps to debug an incident. Use it when AGENTS.md has an `Observability:` line, or when the user asks for Grafana, Loki, Prometheus, Tempo, Alloy, OpenTelemetry, a dashboard, an alert, centralised logs, or how to find why a request failed or was slow across services. Without that line and without such a request, do not use it and do not propose it. The shape of a log line belongs to structured-logging.
---

# Observability (optional)

Three signals, one question each:

| Signal | Answers | Path |
|---|---|---|
| Metric | Is something wrong? | app `/metrics` <- Prometheus |
| Trace | Where is it slow or broken? | app -> OTLP -> Alloy -> Tempo |
| Log | Why? | app stdout -> Alloy -> Loki |

Grafana reads all three. Alloy is the only collector: do not add a separate OTel Collector.

## Turn it on per project

One top-level line in the project's `AGENTS.md`. No line means off, and that is a normal choice.

| Line | Use when | App code changes |
|---|---|---|
| none | Small project; the platform's own log view is enough | none |
| `Observability: logs` | Logs must be searched later, across services, or raise alerts | none when the app follows `structured-logging` |
| `Observability: logs, metrics` | Long-range graphs of rate, errors and latency are needed | Go API: one middleware, one internal port |
| `Observability: logs, metrics, traces` | Several services call each other, or `request_id` cannot show which hop is slow | Go API: OTel SDK, DB and HTTP client instrumentation |

Rules:

- Wire only the signals on the line. Never add one "for later".
- Tracing and metrics go in the Go services. Next.js and TanStack Start only forward `x-request-id`
  (the reason is in `structured-logging`, "Deliberately out of scope").
- The app never depends on the stack: when Alloy, Loki or Tempo is down, requests still succeed and
  telemetry is dropped.

## Where it lives

```
<api repo>/internal/
  middleware/request_id.go, logging.go   always (backend-standard starter)
  middleware/metrics.go                  metrics only
  middleware/tracing.go                  traces only
  database/tracing.go                    traces only
  observability/tracing.go               traces only
observability-stack/                     its own repo: one per server, shared by projects
```

Handlers, services and repositories import none of it; they only pass `ctx`.

## Shared names

The three signals join only when these match exactly.

| Meaning | Log field | Metric label | Trace attribute |
|---|---|---|---|
| Deploy unit | `service` | `service` | `service.name` |
| Environment | `env` | `env` | `deployment.environment.name` |
| Route pattern | `path` | `http_route` | `http.route` |
| Status | `status` | `http_response_status_code` | `http.response.status_code` |
| Trace | `trace_id` | none | trace id |

A route is always the pattern (`/api/v1/items/:id`), never the resolved URL. An unmatched one is `/` or its group (Echo: empty, or the group with `/*`).

## Logs

- `structured-logging` owns the fields. This skill adds one, only when traces are on: `trace_id`, bound
  once to the request logger by the middleware, never by hand.
- `request_id` stays in every project. It is the id a user reports; `trace_id` is for the team.
- Loki labels are `service`, `env` and `level` only. Ids stay in the line and are filtered with `| json`.
- Only containers that opt in by label are collected.

## Metrics

- One histogram: `http_server_request_duration_seconds` (the OpenTelemetry name), with the labels
  `http_request_method`, `http_route`, `http_response_status_code`. Rate, error ratio and p95 all come
  from it, so do not add a separate request counter.
- Buckets: `0.005 0.01 0.025 0.05 0.075 0.1 0.25 0.5 0.75 1 2.5 5 7.5 10`.
- Never use a user, order, request or trace id, or free text, as a label.
- A business metric is added only when someone names the decision it supports.

## Traces

| Point | Span |
|---|---|
| Inbound request, DB query, call to another API | yes, from a library |
| A service step with real work or several stages | by hand when needed, named like the log `event` (`order.create`) |
| Every function, every repository method | no |

- Pass `ctx` through every layer. `context.Background()` inside a request breaks the trace.
- Propagate with W3C `traceparent`.
- The app sends every trace; Alloy decides after the request ends: keep all errors, keep all slower than
  1 s, keep 10% of the rest. Sampling in the app would lose the failures.
- All spans of one trace must reach the same Alloy instance.

## Security

These hold for every signal. A failed item blocks the task.

**What leaves the app**

- Never record a password, token, cookie, `Authorization` header, request or response body, email, full
  phone, account or national id number.
- **Database error text can carry user data** (MySQL: `Duplicate entry 'mali@example.com'`). Record the
  driver code and the constraint name, not the text. `utils.ErrField` does this for the log; the span needs it too.
- **URLs can carry tokens.** The stock Fiber tracing middleware records the query string (v2 also the full
  URL and client IP), so use ours. Alloy also deletes those attributes and exception text, for other services.
- SQL in a span is the placeholder form (`WHERE id = ?`), never with values.

**What comes in**

- An inbound `x-request-id` is accepted only when it is a UUID; otherwise a new one is made
  (`middleware.RequestID` in the starter; the frameworks' own middleware does not check).
- A public API starts a new trace and ignores `traceparent` from the internet. Only internal services
  continue one. Never send `traceparent` to a third party.

**The stack**

- Only Grafana is public: HTTPS, login required, anonymous access and sign-up off. Loki, Prometheus,
  Tempo, Alloy, OTLP and `/metrics` stay on the private network.
- No default password: the Compose file refuses to start when one is not set.
- Alloy never mounts the Docker socket, which equals root on the host. It reads through a read-only
  socket proxy. That proxy can still read container environment variables: only Alloy joins its network.
- Most people get the Viewer role. Customers whose data must not mix get separate stacks.
- Loki is not an audit log. Records that law or a contract requires are kept in the database.

## Retention and alerts

Starting values; confirm with the project before production.

| Signal | Keep | | Alert | Fires when |
|---|---|---|---|---|
| Logs | 30 days | | Errors | 5xx above 5% of requests for 5 min |
| Metrics | 90 days | | Latency | p95 above 1 s for 10 min |
| Traces | 7 days | | Silence | no log from a service that normally writes for 10 min |

Every alert names the service, links to the dashboard and has a person who receives it. An alert that
nobody acts on is deleted.

## Debugging an incident

1. **Have a `request_id`?** Search it across all services; the lines read top to bottom as one story.
2. **No id?** Open the dashboard: which `service` and `path` is failing or slow, and since when.
3. **Open one failing line.** `event` and `step` say where, `err.code` says why, the entity ids and
   `actor_id` say for whom.
4. **Slow, or several services?** Follow `trace_id` to the trace; the longest span is the suspect.
5. **The line did not answer it?** Fix the log line too, in the same change as the bug.

All lines of one request, in every service:

```logql
{env="prod"} |= "<id>" | json | request_id="<id>"
```

Error lines of one service, without the request summary:

```logql
{service="shop-api", env="prod", level="error"} | json | event!="http.request"
```

The error the user sees shows its `request_id`, so support can start at step 1.

## Done when

- [ ] Only the signals on the `Observability:` line are wired
- [ ] One failing request is found by `request_id` in Grafana, and by `trace_id` when traces are on
- [ ] Leak test: send a request with a fake password, token and email in the body, header, query and a
      duplicate-key insert; none of the values appears in Loki, Prometheus or Tempo
- [ ] With the stack stopped, the API still answers
- [ ] From outside, only Grafana answers, and it asks for a login
- [ ] A test alert reached the person who should get it
- [ ] Retention is set, and the disk has room for it

## References

Read only the ones for the signals on the line:

- `references/logs.md`: starting the stack, container labels, alerts (always)
- `references/metrics.md`: the middleware, the internal port, Prometheus
- `references/tracing.md`: the OTel SDK, middleware, database and HTTP client wiring, Alloy sampling, Tempo
- `references/debug.md`: real log lines, a trace and a metric of one failure, and more queries (read it when debugging)
- `assets/stack/`: the Compose stack, data sources, dashboard and alerts; `assets/go/`: the Go files
