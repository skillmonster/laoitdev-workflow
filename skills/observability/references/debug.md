# Debugging, with real output

Everything below was captured from the sample API running on this stack (`shop-api`, Fiber v2, MySQL), ids included.

## One failure, three signals

A user reports `request_id` `29d56e9f-1534-45ea-bbf2-dffcf5cf0969`: creating an account failed.

**Log**: search the id on the dashboard. Two lines: the cause (service) and the summary (request line).

```json
{"level":"error","time":"2026-12-24T17:28:07.889Z","message":"user create failed","service":"shop-api","env":"staging","request_id":"29d56e9f-1534-45ea-bbf2-dffcf5cf0969","trace_id":"e4845d31c86090c7e1a9b29fbd712fe2","actor_id":"1","event":"user.create","step":"insert","err":{"type":"database","message":"mysql error 1062","code":"1062","constraint":"users.uk_users_username"}}
{"level":"error","time":"2026-12-24T17:28:07.889Z","message":"request completed","service":"shop-api","env":"staging","request_id":"29d56e9f-1534-45ea-bbf2-dffcf5cf0969","trace_id":"e4845d31c86090c7e1a9b29fbd712fe2","event":"http.request","method":"POST","path":"/api/v1/users","status":500,"duration_ms":49,"actor_id":"1","err":{"type":"*errors.Error","message":"failed to create user","status":500,"code":"INTERNAL_ERROR"}}
```

Read: `user.create` failed at `insert`, on the unique key `uk_users_username`. The username is taken and the service checks
only the email first. Fix: check the username too and return a 409.

**Trace**: `trace_id` opens it.

```
POST /api/v1/users   49.8 ms  ERROR  http.response.status_code=500
├─ SELECT             0.1 ms         SELECT id FROM users WHERE email = ?
└─ INSERT             0.9 ms         INSERT INTO users (...) VALUES (?,...)  error.type=1062  db.constraint=users.uk_users_username
```

The 48 ms between the two queries have no span: that is bcrypt, which is slow by design.

**Metric**: the same request counted, with no id.

```
http_server_request_duration_seconds_bucket{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users",le="0.025"} 0
http_server_request_duration_seconds_bucket{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users",le="0.05"} 1
http_server_request_duration_seconds_bucket{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users",le="0.1"} 1
http_server_request_duration_seconds_bucket{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users",le="+Inf"} 1
http_server_request_duration_seconds_sum{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users"} 0.049820917
http_server_request_duration_seconds_count{http_request_method="POST",http_response_status_code="500",http_route="/api/v1/users"} 1
```

## Every kind of log line

| Case | Level | Lines |
|---|---|---|
| Success | info | request line |
| 400, 401, 403, 404, 409, 422 | warn | request line with `err` |
| Unexpected failure (500) | error | service line with the cause, then the request line |
| Panic | error | `http.panic`, then the request line |
| Service start, stop | info | one line, no `request_id` |

```json
{"level":"info","time":"2026-12-24T17:26:22.029Z","message":"server starting","service":"shop-api","env":"staging","addr":":8080"}
{"level":"info","time":"2026-12-24T17:28:07.892Z","message":"request completed","service":"shop-api","env":"staging","request_id":"4c2deb3e-deab-4ae5-a463-1de52e15605f","trace_id":"a7b50db92bb0b4b709764c2977cf864c","event":"http.request","method":"GET","path":"/api/v1/users/:id","status":200,"duration_ms":0,"actor_id":"1","path_id":"1"}
{"level":"warn","time":"2026-12-24T17:28:07.893Z","message":"request completed","service":"shop-api","env":"staging","request_id":"364db0c6-e553-4e16-9baf-b86a3b8bd19b","trace_id":"b87d7478e0ca16fcd48b56fdfe647d3d","event":"http.request","method":"GET","path":"/api/v1/users/:id","status":404,"duration_ms":0,"actor_id":"1","path_id":"9999","err":{"type":"*errors.Error","message":"User 9999 not found","status":404,"code":"NOT_FOUND"}}
{"level":"error","time":"2026-12-24T17:28:09.097Z","message":"panic recovered","service":"shop-api","env":"staging","request_id":"3617639f-4984-4bd2-abe6-52946bb2a1b0","trace_id":"112493183b9bf7d858729c50d8d9a5e6","actor_id":"1","event":"http.panic","method":"GET","path":"/api/v1/panic","err":{"type":"middleware.panicError","message":"boom"}}
```

## A slow request

```
GET /api/v1/slow     1200.3 ms       http.response.status_code=200
└─ SELECT            1200.2 ms       SELECT SLEEP(1.2)
```

The database span fills the request: look at the query and its index. A long request with short children means our own code
or a call without a span.

## Across two services

`shop-api` calls `payment-api`; the insert fails there (PostgreSQL). One `request_id`, one trace, three log lines.

```
POST /api/v1/orders            [shop-api]      1.1 ms  ERROR
└─ POST payment-api            [shop-api]      1.0 ms  ERROR  http.response.status_code=500
   └─ POST /api/v1/payments    [payment-api]   0.7 ms  ERROR
      └─ INSERT                [payment-api]   0.6 ms         error.type=23505  db.constraint=uk_payments_email
```

Follow the errors down: the deepest span is the cause, the ones above only pass it on. Two separate traces instead of one
means the caller lacks `Transport{Internal: true}`, the callee runs `Tracing(false)`, or `ctx` was not passed to the request.

## Queries

```logql
# slow requests, whatever their status
{service="shop-api", env="prod"} | json | event="http.request" | duration_ms > 1000

# everything one user did
{env="prod"} |= "\"actor_id\":\"45\"" | json | actor_id="45"

# which database error, how often
sum by (service, err_code, err_constraint) (count_over_time({env="prod", level="error"} | json | err_type="database" [1h]))

# failed logins, 5-minute count
sum by (service) (count_over_time({env="prod", level="warn"} | json | event="auth.login" [5m]))

# lines that are not JSON: crashes before the logger exists
{service="unparsed"}
```

Put a text filter (`|= "<id>"`) before `| json` when searching for one id: Loki then parses only the matching lines.
