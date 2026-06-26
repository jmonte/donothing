# Configuration

All configuration is passed to `New(...)` as functional options, or fluently
through `NewBuilder()`. This page documents every available option.

---

## WithConcurrency

```go
donothing.WithConcurrency(n int) Option
```

Sets the number of goroutines the `Processor` uses internally. Does not affect
`Engine.Do` or `Engine.Execute` directly — those are already goroutine-safe and
concurrency is controlled by the caller.

**Default:** `1`  
**Minimum:** `1` (zero returns `ErrInvalidConcurrency` from `NewProcessor`)

---

## WithTimeout

```go
donothing.WithTimeout(d time.Duration) Option
```

Wraps every `Execute` call in a `context.WithTimeout`. If nothing cannot be
completed within `d`, `ErrContextCancelled` is returned.

Since nothing always completes in nanoseconds, this timeout is effectively
unreachable in normal operation. It exists for operational symmetry with real
workloads.

**Default:** `0` (no timeout)

---

## WithRetry

```go
donothing.WithRetry(opts RetryOptions) Option

type RetryOptions struct {
    MaxAttempts  int
    InitialDelay time.Duration
    MaxDelay     time.Duration
    Multiplier   float64
}
```

Configures exponential-backoff retry for failed nothing operations.

| Field | Description | Default |
|---|---|---|
| `MaxAttempts` | Total attempts including the first. `0` means no retries. | `1` |
| `InitialDelay` | Sleep before the first retry. `0` means retry immediately. | `0` |
| `MaxDelay` | Upper bound on delay growth. `0` means no cap. | `0` |
| `Multiplier` | Factor applied to the delay after each retry. | `2.0` |

Example — up to 5 attempts, starting at 100ms, capped at 2s:

```go
donothing.WithRetry(donothing.RetryOptions{
    MaxAttempts:  5,
    InitialDelay: 100 * time.Millisecond,
    MaxDelay:     2 * time.Second,
    Multiplier:   2.0,
})
```

---

## WithMiddleware

```go
donothing.WithMiddleware(mw Middleware) Option
```

Appends a middleware to the execution chain. See the [Middleware](Middleware)
page for details. Can be called multiple times; middleware is applied
outermost-first.

---

## WithHooks

```go
donothing.WithHooks(h Hooks) Option

type Hooks struct {
    BeforeNothing func(ctx any)
    AfterNothing  func(ctx any, err error)
    OnRetry       func(attempt int, delay time.Duration)
}
```

Registers lifecycle callbacks. Any nil field is silently ignored.

| Hook | When it fires |
|---|---|
| `BeforeNothing` | Immediately before the middleware chain is entered |
| `AfterNothing` | After the middleware chain returns (success or error) |
| `OnRetry` | Before each retry attempt (not before the initial attempt) |

---

## WithVerbose

```go
donothing.WithVerbose(v bool) Option
```

Enables verbose internal logging. Currently a no-op (stored in config for future
use). Pass `true` in development environments to future-proof your setup.

**Default:** `false`

---

## Builder equivalents

Every option above has a matching builder method:

```go
donothing.NewBuilder().
    WithConcurrency(8).
    WithTimeout(5 * time.Second).
    WithRetry(donothing.RetryOptions{MaxAttempts: 3}).
    WithMiddleware(donothing.LoggingMiddleware("svc")).
    WithHooks(donothing.Hooks{BeforeNothing: func(any) { /* ... */ }}).
    WithVerbose(true).
    Build()
```
