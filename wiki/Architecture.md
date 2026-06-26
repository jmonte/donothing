# Architecture

This page describes the internal design of `donothing`. Understanding it will
help you extend the library without accidentally causing it to do something.

---

## Overview

```
User code
    │
    ▼
┌───────────────────────────────────────────────────────────┐
│                         Engine                            │
│                                                           │
│  Execute(ctx, *Payload) ──► doWithRetry                   │
│                                 │                         │
│                                 ▼                         │
│                        Middleware Chain                    │
│                        ┌────────────────────────────┐     │
│                        │  Middleware N               │     │
│                        │    Middleware N-1           │     │
│                        │      ...                    │     │
│                        │        Middleware 1         │     │
│                        │          core handler       │     │
│                        │          (does nothing)     │     │
│                        └────────────────────────────┘     │
│                                 │                         │
│                                 ▼                         │
│                           *Result, error                  │
└───────────────────────────────────────────────────────────┘
```

---

## Core Types

### Engine

The `Engine` is the central orchestrator. It is created once (via `New` or
`NewBuilder`) and is safe for concurrent use by any number of goroutines.

Internally it holds:
- `cfg *engineConfig` — immutable after construction
- `handler HandlerFunc` — the composed middleware chain, built once at `New()`
- `ops atomic.Int64` — lock-free operation counter

### HandlerFunc and Middleware

```go
type HandlerFunc func(ctx context.Context, p *Payload) (*Result, error)
type Middleware  func(next HandlerFunc) HandlerFunc
```

This is the classic "onion" model used by Go HTTP frameworks. The chain is
assembled at construction time (not per-call), so there is zero allocation
overhead in the hot path from chaining.

### Payload and Result

`Payload` is the input. It carries an ID (for correlation), priority (ignored),
and a metadata map (passed through unchanged). `Result` mirrors back the payload
ID, carries timing, and records how many retry attempts were made.

Neither type does anything. They are pure data.

---

## Request Lifecycle

1. `Execute(ctx, payload)` is called.
2. If `WithTimeout` is set, a child context with deadline is created.
3. `TotalOperations` counter is incremented atomically.
4. `BeforeNothing` hook fires (if set).
5. `doWithRetry` is entered.
6. The composed handler chain is called: outermost middleware first, innermost last.
7. The innermost "core handler" runs. It creates a `Result` and returns `nil` error.
8. Middleware unwrap in reverse order.
9. On success (`err == nil`), the attempt count is stamped on the result and
   `doWithRetry` returns immediately.
10. On error, retry logic applies: `OnRetry` hook fires, backoff delay is observed,
    and the chain is called again. After `MaxAttempts`, the last error is returned.
11. `result.Duration` is set from the wall clock.
12. `AfterNothing` hook fires (if set).
13. `Execute` returns `(*Result, nil)`.

---

## Registry

The `Registry` is a separate, independent component. It maintains a
`map[string]Doer` protected by a `sync.RWMutex`. `DoAll` fans out to all
registered Doers concurrently using one goroutine per Doer (no worker pool —
Doers are assumed to be instant because they do nothing).

---

## Processor

The `Processor` is a thin fan-out wrapper around `Engine`. It accepts a slice
of `*Payload`, submits them all concurrently bounded by a semaphore channel of
size `concurrency`, and collects results.

---

## Design Decisions

| Decision | Rationale |
|---|---|
| Middleware chain built at `New()`, not per-call | Zero per-call allocation from chaining |
| `atomic.Int64` for operation counter | Avoids mutex for a hot-path counter |
| External test package (`donothing_test`) | Enforces API-only access; keeps tests honest |
| No external dependencies | Nothing needs nothing |
| `Payload.WithMetadata` returns a copy | Payloads are value-safe across goroutines |
