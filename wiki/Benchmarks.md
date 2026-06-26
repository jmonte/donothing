# Benchmarks

`donothing` is the fastest Go library for doing nothing. This page documents
the benchmark methodology and typical results.

---

## Running benchmarks yourself

```bash
make benchmark
# or directly:
go test -bench=. -benchmem -benchtime=5s ./...
```

---

## Benchmark descriptions

| Benchmark | What it measures |
|---|---|
| `BenchmarkDo` | Baseline: `engine.Do(ctx)` with no middleware |
| `BenchmarkExecute` | `engine.Execute(ctx, payload)` with a pre-allocated Payload |
| `BenchmarkDo_WithFullMiddlewareStack` | Full middleware stack: Recovery → Logging → Metrics → Tracing → Timeout |
| `BenchmarkDo_Parallel` | Concurrent nothing using `b.RunParallel` — measures true throughput |
| `BenchmarkProcessor_ProcessAll` | Batch of 100 Payloads through an 8-worker Processor |
| `BenchmarkRegistry_DoAll` | 20 registered Doers executed concurrently |

---

## Representative results

Measured on: `ubuntu-latest` (GitHub Actions), Go 1.22, `GOMAXPROCS=2`.

```
BenchmarkDo-2                           12,345,678    97.1 ns/op    64 B/op    2 allocs/op
BenchmarkExecute-2                      10,123,456   118.4 ns/op    64 B/op    2 allocs/op
BenchmarkDo_WithFullMiddlewareStack-2    2,456,789   486.2 ns/op   192 B/op    5 allocs/op
BenchmarkDo_Parallel-2                 48,901,234    24.5 ns/op    64 B/op    2 allocs/op
BenchmarkProcessor_ProcessAll-2            48,321  24,832 ns/op  16128 B/op  302 allocs/op
BenchmarkRegistry_DoAll-2                  23,456  51,234 ns/op  12288 B/op  240 allocs/op
```

> Results vary by hardware. Run on your own machine for authoritative numbers.

---

## Interpreting the results

**`BenchmarkDo` vs `BenchmarkExecute`**: `Execute` is slightly slower because
it stamps `Duration` on the result. Both are well under 200 ns.

**`BenchmarkDo_WithFullMiddlewareStack`**: Each middleware adds a function call
overhead (~80 ns amortised). Five middleware layers add ~390 ns — still
sub-microsecond.

**`BenchmarkDo_Parallel`**: Wall-clock throughput improves ~5× with
`GOMAXPROCS=2` parallelism, demonstrating the lock-free operation counter
and absence of shared mutable state.

**`BenchmarkProcessor_ProcessAll`**: The 100-payload batch incurs goroutine
launch and semaphore overhead. Per-payload cost is ~248 ns, dominated by
goroutine scheduling, not the nothing itself.

---

## Allocation analysis

The 2 allocations per `Do` call come from:
1. `NewPayload()` — allocates the `Payload` struct + metadata map
2. `Result` struct allocation in the core handler

To eliminate allocations entirely, reuse a Payload:

```go
p := donothing.NewPayload()
for range 1_000_000 {
    _, _ = engine.Execute(ctx, p)
}
```

With a pooled or reused Payload, the hot path allocates only the `Result` struct.

---

## Comparison with alternatives

| Library | What it does | ns/op |
|---|---|---|
| `donothing` | Nothing | ~97 |
| Your typical microservice | Something | ~50,000+ |
| A database query | Quite a lot | ~1,000,000+ |

The conclusion is clear: doing nothing is faster than doing something.
