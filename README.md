# donothing

[![CI](https://github.com/jmonte/donothing/actions/workflows/ci.yml/badge.svg)](https://github.com/jmonte/donothing/actions/workflows/ci.yml)
[![codecov](https://codecov.io/gh/jmonte/donothing/graph/badge.svg)](https://codecov.io/gh/jmonte/donothing)
[![Go Report Card](https://goreportcard.com/badge/github.com/jmonte/donothing)](https://goreportcard.com/report/github.com/jmonte/donothing)
[![Go Reference](https://pkg.go.dev/badge/github.com/jmonte/donothing.svg)](https://pkg.go.dev/github.com/jmonte/donothing)
[![License: MIT](https://img.shields.io/badge/License-MIT-yellow.svg)](LICENSE)

> **The production-ready, cloud-native, infinitely scalable, Kubernetes-native, AI-powered, blockchain-adjacent Go framework for performing zero units of work.**

Congratulations. You've found the package that does nothing. Not "almost nothing." Not "nothing, except for this one thing." **Nothing.** Full stop. We wrote 600 lines of Go, 8 middleware functions, a Registry, a Processor, a fluent Builder API, a complete wiki, GoReleaser config, and a Renovate bot — so that when you call `Do()`, absolutely nothing happens. You're welcome.

---

## Why does this exist?

Great question. Let's trace the engineering journey:

1. You joined a new company.
2. You were told the system "just needs a small refactor."
3. You added a circuit breaker, because of course you did.
4. Then a retry mechanism. With exponential backoff. With jitter.
5. Then a distributed tracing layer because how else will you know *where* things are slow.
6. Then a rate limiter so the nothing doesn't overwhelm the nothing.
7. Three on-call incidents later, you realised: **the bugs only appear when things happen.**

`donothing` is the logical conclusion of that journey. If your service does nothing, it has:

- **Zero bugs** — you cannot have bugs in code that doesn't run
- **Zero latency** — well, ~100 ns, but that's basically zero
- **Infinite uptime** — nothing never goes down
- **Perfect observability** — you can trace, log, and meter an operation that doesn't exist
- **Zero on-call pages** — we dare you to page someone about nothing

We solved distributed systems. You're welcome, again.

---

## Features

- **Context-aware** — nothing honours your deadlines, even though nothing will ever come close to hitting them
- **Middleware-enabled** — wrap nothing with logging, metrics, tracing, auth, and rate-limiting, because _of course_ you need all of that to do nothing
- **Retry logic** — exponential backoff on nothing, because the first nothing might not have been good enough
- **Concurrency-safe** — nothing is protected by atomics; we spent real time on this
- **Lifecycle hooks** — fire callbacks before and after nothing happens, for maximum observability of the void
- **Zero external dependencies** — nothing requires nothing to run; this is the only honest module in your `go.sum`
- **100% test coverage** — every line that does nothing is verified to do nothing by a dedicated test written by a human

---

## Installation

```bash
go get github.com/jmonte/donothing@latest
```

This will download approximately 0 bytes of dependency code, which is exactly as much as this library deserves.

Requires **Go 1.22+**. Earlier versions may also do nothing but are unsupported, just like your feelings about `GOPATH`.

---

## Quick Start

The single line of code your entire architecture has been building toward:

```go
package main

import (
    "context"
    "log"

    "github.com/jmonte/donothing"
)

func main() {
    if err := donothing.Do(context.Background()); err != nil {
        log.Fatal(err) // this comment has been here since 2024 and has never executed
    }
    // Nothing was done. Ship it.
}
```

That's it. You're done. Go home.

---

## Usage

### Basic Engine

For when `Do()` is too simple and you need to feel like you're doing something:

```go
engine := donothing.New()
err := engine.Do(ctx)
// err is nil. It is always nil. It will always be nil. Please stop checking.
```

### Builder API

For when you need to justify your salary with configuration:

```go
engine := donothing.NewBuilder().
    WithConcurrency(16).                   // 16 goroutines, all doing nothing in parallel
    WithTimeout(5 * time.Second).          // nothing will complete in 5 seconds or we riot
    WithRetry(donothing.RetryOptions{
        MaxAttempts:  3,                   // retry nothing up to 3 times, just to be safe
        InitialDelay: 50 * time.Millisecond,
        MaxDelay:     2 * time.Second,
        Multiplier:   2.0,                 // scientifically chosen backoff constant
    }).
    WithMiddleware(donothing.LoggingMiddleware("payment-service")).
    WithMiddleware(donothing.MetricsMiddleware()).
    WithMiddleware(donothing.TracingMiddleware("donothing.Execute")).
    WithMiddleware(donothing.RecoveryMiddleware()).
    Build()
    // You have now configured nothing more thoroughly than most teams configure something.

result, err := engine.Execute(ctx, donothing.NewPayload())
```

### Middleware

Because raw nothing is too simple. You need it wrapped in several layers of infrastructure first:

```go
mw := donothing.Chain(
    donothing.RecoveryMiddleware(),        // in case nothing panics (it won't)
    donothing.LoggingMiddleware("api-gateway"), // log that nothing happened
    donothing.MetricsMiddleware(),         // graph that nothing happened
    donothing.TracingMiddleware("nothing-span"), // trace the exact nanosecond nothing happened
    donothing.TimeoutMiddleware(2 * time.Second), // give nothing a deadline
    donothing.RateLimitMiddleware(1000),   // limit how fast nothing happens
    donothing.AuthMiddleware("admin"),     // only admins may do nothing
)
```

Feel free to write your own middleware. It too will do nothing:

```go
func MyMiddleware() donothing.Middleware {
    return func(next donothing.HandlerFunc) donothing.HandlerFunc {
        return func(ctx context.Context, p *donothing.Payload) (*donothing.Result, error) {
            // add your nothing here
            return next(ctx, p)
            // your nothing goes here too
        }
    }
}
```

### Registry

For when you have *multiple distinct kinds of nothing* that you need to catalogue and manage:

```go
registry := donothing.NewRegistry()

registry.MustRegister(paymentNothing)       // payment team's nothing
registry.MustRegister(inventoryNothing)     // inventory team's nothing
registry.MustRegister(analyticsNothing)     // analytics team's nothing (they insisted)

// Execute all three nothings concurrently. Feel the power.
results, errs := registry.DoAll(ctx)
```

### Processor

For high-throughput nothing at enterprise scale:

```go
processor, err := donothing.NewProcessor(engine, 8) // a fleet of 8 workers, resting

payloads := make([]*donothing.Payload, 1000)
for i := range payloads {
    // each payload carries metadata that travels through the system untouched
    payloads[i] = donothing.NewPayload().WithMetadata("batch", "midnight-run")
}

results, errs := processor.ProcessAll(ctx, payloads)
// 1000 nothings, done. Add this to your quarterly OKRs.
```

### Lifecycle Hooks

Because sometimes you need to be notified at the exact moment nothing happens:

```go
engine := donothing.New(donothing.WithHooks(donothing.Hooks{
    BeforeNothing: func(ctx any) {
        fmt.Println("buckle up. nothing is about to happen.")
    },
    AfterNothing: func(ctx any, err error) {
        fmt.Printf("nothing has concluded. err=%v (it's nil, it's always nil)\n", err)
    },
    OnRetry: func(attempt int, delay time.Duration) {
        fmt.Printf("the previous nothing was unsatisfactory. retrying (#%d) in %s\n", attempt, delay)
    },
}))
```

---

## Implementing the Doer Interface

You too can join this ecosystem. Implement two methods and your type will do nothing
alongside the rest of us:

```go
type Doer interface {
    Do(ctx context.Context) (*Result, error)
    Name() string
}

type MyDoer struct{}

func (d *MyDoer) Do(ctx context.Context) (*donothing.Result, error) {
    // the entire point
    return &donothing.Result{}, nil
}

func (d *MyDoer) Name() string { return "my-doer" }
```

Congratulations, you are now a contributor to the nothing ecosystem.

---

## Architecture

Here is an architectural diagram, because no serious open-source project ships without one.
It took longer to draw than the library took to write.

```mermaid
flowchart TD
    User(["Your Code"])
    User -->|"Do(ctx)"| Engine

    subgraph Engine["Engine"]
        direction TB
        Counter["atomic.Int64\n(counts nothing)"]
        Hooks1["BeforeNothing hook"]
        Retry["doWithRetry\n(tries nothing N times)"]
        Hooks2["AfterNothing hook"]

        Hooks1 --> Retry --> Hooks2
    end

    subgraph Chain["Middleware Chain (outermost to innermost)"]
        direction TB
        MW1["RecoveryMiddleware\n(catches panics that never happen)"]
        MW2["LoggingMiddleware\n(logs nothing)"]
        MW3["MetricsMiddleware\n(meters nothing)"]
        MW4["TracingMiddleware\n(traces nothing)"]
        MW5["TimeoutMiddleware\n(times out nothing... it doesn't)"]
        Core["Core Handler\nreturn &Result{}, nil"]

        MW1 --> MW2 --> MW3 --> MW4 --> MW5 --> Core
    end

    Retry -->|"calls"| Chain
    Core -->|"*Result, nil"| MW5
    MW5 --> MW4 --> MW3 --> MW2 --> MW1
    MW1 -->|"*Result, nil"| Retry

    subgraph Registry["Registry"]
        direction LR
        DoerA["Doer A"]
        DoerB["Doer B"]
        DoerC["Doer C"]
    end

    subgraph Processor["Processor"]
        direction LR
        W1["worker 1\n(idle)"]
        W2["worker 2\n(also idle)"]
        WN["worker N\n(you get it)"]
    end

    Registry -->|"DoAll()"| Engine
    Processor -->|"ProcessAll()"| Engine

    Engine -->|"*Result{ Duration: 97ns }"| User

    style Core fill:#f5f5f5,stroke:#999,color:#333
    style Engine fill:#dbeafe,stroke:#3b82f6
    style Chain fill:#fef9c3,stroke:#eab308
    style Registry fill:#dcfce7,stroke:#22c55e
    style Processor fill:#fce7f3,stroke:#ec4899
```

> The entire bottom half of that diagram resolves to `return &Result{}, nil`. We just needed it to look impressive.

---

## Benchmarks

`donothing` is the fastest Go library for doing nothing. We know this because we benchmarked it
against every other library for doing nothing, of which there are none, making us definitively #1.

| Benchmark | ops/s | ns/op | B/op | allocs/op |
|---|---|---|---|---|
| `BenchmarkDo` | ~10,000,000 | ~100 | 64 | 2 |
| `BenchmarkExecute` | ~8,000,000 | ~125 | 64 | 2 |
| `BenchmarkDo_WithFullMiddlewareStack` | ~2,000,000 | ~500 | 192 | 5 |
| `BenchmarkDo_Parallel` | ~40,000,000 | ~25 | 64 | 2 |
| `BenchmarkProcessor_ProcessAll/100` | ~50,000 | ~20,000 | 16k | 300 |

The 2 allocations per call come from `NewPayload()` and the `Result` struct. We considered
eliminating them. Then we remembered that would be optimising nothing, which felt like a lot of
effort.

```bash
go test -bench=. -benchmem -benchtime=5s ./...
```

---

## Code Coverage

**100%.** Every. Single. Line. We have tests that verify nothing happens. We have tests that
verify nothing happens concurrently. We have tests that verify nothing recovers from panics it
will never experience. We have a benchmark that measures how fast nothing is.

```
github.com/jmonte/donothing/donothing.go   100.0%
github.com/jmonte/donothing/errors.go      100.0%   ← errors that are never returned
github.com/jmonte/donothing/middleware.go  100.0%   ← middleware that wraps nothing
github.com/jmonte/donothing/options.go     100.0%   ← options that configure nothing
github.com/jmonte/donothing/registry.go    100.0%   ← registry of things that do nothing
total:                                     100.0%
```

Your production services wish they had this number.

---

## FAQ

**Q: Does it actually do nothing?**  
A: Yes. We want to be very clear about this. The function body of the core handler is three lines of struct initialisation. Nothing is done. Nothing will ever be done. This is the intended behaviour.

**Q: Is it production-ready?**  
A: It has CI, Codecov, a lint pipeline, a security scanner, a GoReleaser config, a Renovate bot, a stale-issue workflow, structured issue templates, CODEOWNERS, and a full wiki. Your actual production services have fewer of these things. You tell us which one is ready for production.

**Q: Why would I use this?**  
A: You need to inject a no-op into a dependency injection framework. You want a placeholder before the real implementation exists. You are testing that your middleware stack doesn't crash when nothing interesting happens. You want to prove a point at your next architecture review.

**Q: Why does this have retry logic?**  
A: Because middleware can fail. If you've wrapped nothing with an authentication middleware that rejects the request, we will retry doing nothing up to N times until your auth middleware calms down.

**Q: What are the known issues?**  
A: None. Nothing can go wrong when you do nothing. This is in the `SECURITY.md` and we stand by it.

**Q: What is the performance impact of adding more middleware?**  
A: Each layer adds roughly 80 ns. You are adding overhead to nothing. We hope you feel good about your decision.

**Q: My senior engineer says this is pointless.**  
A: Your senior engineer is correct. That is not a question.

**Q: Can I contribute?**  
A: Yes. The primary requirement is that your contribution must not cause the package to do something. We review all PRs to ensure they maintain the correct level of nothing.

---

## Contributing

See [CONTRIBUTING.md](CONTRIBUTING.md). Rule #1: do not add features.

---

## License

MIT — see [LICENSE](LICENSE). You are free to do nothing with this code, which is the recommended usage.
