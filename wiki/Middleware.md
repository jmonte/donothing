# Middleware

Middleware is the primary extension point in `donothing`. It lets you wrap
every nothing operation with cross-cutting concerns without touching the core.

---

## How middleware works

```go
type Middleware  func(next HandlerFunc) HandlerFunc
type HandlerFunc func(ctx context.Context, p *Payload) (*Result, error)
```

Each middleware receives the `next` handler in the chain and returns a new
`HandlerFunc` that wraps it. Middleware added via `WithMiddleware` is applied
outermost-first: the first middleware you add is the first to run on the way in
and the last to run on the way out.

---

## Built-in middleware

### LoggingMiddleware

Logs the start and completion of every nothing operation.

```go
donothing.WithMiddleware(donothing.LoggingMiddleware("payment-service"))
```

Emits (to `fmt.Sprintf` — wire in your logger of choice):
```
[payment-service] donothing: starting nothing operation id=donothing-1
[payment-service] donothing: completed nothing operation id=donothing-1 elapsed=312ns err=<nil>
```

### MetricsMiddleware

Placeholder for Prometheus/OpenMetrics instrumentation. The hooks are present;
wire in your metrics library.

```go
donothing.WithMiddleware(donothing.MetricsMiddleware())
```

Intended metrics:
- `donothing_operations_total` (counter)
- `donothing_operation_duration_seconds` (histogram)
- `donothing_operation_errors_total` (counter)

### TracingMiddleware

Placeholder for OpenTelemetry span creation around nothing.

```go
donothing.WithMiddleware(donothing.TracingMiddleware("donothing.Execute"))
```

Uncomment the `tracer.Start` call and import `go.opentelemetry.io/otel` to activate.

### RecoveryMiddleware

Catches panics from downstream middleware or the core handler and converts them
to errors. Since the core handler cannot panic (it does nothing), this exists
for safety when user middleware is in the chain.

```go
donothing.WithMiddleware(donothing.RecoveryMiddleware())
```

**Place this as the outermost middleware** so it catches panics from everything inside.

### TimeoutMiddleware

Enforces a per-operation deadline, independent of any deadline on the incoming
context.

```go
donothing.WithMiddleware(donothing.TimeoutMiddleware(2 * time.Second))
```

### RateLimitMiddleware

Structure for a token-bucket rate limiter. Wire in your preferred implementation.

```go
donothing.WithMiddleware(donothing.RateLimitMiddleware(1000)) // 1000 nothing/sec
```

### AuthMiddleware

Validates that the caller holds a required role before nothing is done. By
default, everyone is permitted to do nothing.

```go
donothing.WithMiddleware(donothing.AuthMiddleware("admin"))
```

---

## Composing middleware with Chain

`Chain` composes multiple middleware into a single one:

```go
mw := donothing.Chain(
    donothing.RecoveryMiddleware(),      // outermost — catches everything
    donothing.LoggingMiddleware("api"),
    donothing.MetricsMiddleware(),
    donothing.TracingMiddleware("span"),
    donothing.TimeoutMiddleware(5 * time.Second),
    donothing.RateLimitMiddleware(500),
    donothing.AuthMiddleware("user"),    // innermost
)

engine := donothing.New(donothing.WithMiddleware(mw))
```

---

## Writing custom middleware

```go
func CorrelationMiddleware(header string) donothing.Middleware {
    return func(next donothing.HandlerFunc) donothing.HandlerFunc {
        return func(ctx context.Context, p *donothing.Payload) (*donothing.Result, error) {
            // enrich payload before nothing
            p = p.WithMetadata("correlation_id", p.ID)
            return next(ctx, p)
        }
    }
}
```

Custom middleware must:

1. Call `next(ctx, p)` and return its result (or a synthesised error).
2. Be safe for concurrent use — it may be called from multiple goroutines simultaneously.
3. Not do anything. (Optional but strongly recommended.)

---

## Execution order example

Given:
```go
donothing.New(
    donothing.WithMiddleware(A),
    donothing.WithMiddleware(B),
    donothing.WithMiddleware(C),
)
```

Call flow:
```
→ A.before
  → B.before
    → C.before
      → core handler (does nothing)
    ← C.after
  ← B.after
← A.after
```
