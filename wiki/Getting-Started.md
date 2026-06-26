# Getting Started

This page walks you from installation to a production-ready nothing deployment
in under five minutes.

---

## Prerequisites

- Go **1.22** or later (`go version`)
- A module-enabled project (`go.mod` present)

---

## Installation

```bash
go get github.com/jmonte/donothing@latest
```

Verify the installation:

```bash
go list -m github.com/jmonte/donothing
# github.com/jmonte/donothing v1.0.0
```

---

## Your first nothing

The absolute minimum to do nothing:

```go
package main

import (
    "context"
    "log"

    "github.com/jmonte/donothing"
)

func main() {
    if err := donothing.Do(context.Background()); err != nil {
        log.Fatal(err) // this line is unreachable
    }
    // nothing was done. you're done.
}
```

---

## Creating an Engine

`donothing.Do` uses the package-level `DefaultEngine`. For production usage,
create your own engine so you can configure it:

```go
engine := donothing.New(
    donothing.WithConcurrency(8),
    donothing.WithTimeout(5 * time.Second),
)

if err := engine.Do(ctx); err != nil {
    // still unreachable
}
```

---

## Using the Builder

The `Builder` provides a fluent interface for the same options:

```go
engine := donothing.NewBuilder().
    WithConcurrency(8).
    WithTimeout(5 * time.Second).
    WithMiddleware(donothing.LoggingMiddleware("my-service")).
    WithMiddleware(donothing.MetricsMiddleware()).
    WithRetry(donothing.RetryOptions{MaxAttempts: 3}).
    Build()
```

---

## Working with Payloads

`Execute` accepts a `*Payload` and returns a `*Result` with telemetry:

```go
payload := donothing.NewPayload().
    WithMetadata("request_id", "abc-123").
    WithMetadata("env", "production")

result, err := engine.Execute(ctx, payload)
if err != nil {
    // still unreachable
}

fmt.Printf("nothing took %s\n", result.Duration)
fmt.Printf("attempts: %d\n", result.Attempts)
```

---

## Next steps

- [Architecture](Architecture) — understand the internals
- [Middleware](Middleware) — add observability around nothing
- [Registry](Registry) — manage multiple Doers
- [Configuration](Configuration) — all available options
