# FAQ

---

### Does it actually do nothing?

Yes. Completely. Nothing is done. The core handler is:

```go
func(ctx context.Context, p *Payload) (*Result, error) {
    return &Result{
        PayloadID: p.ID,
        Metadata:  p.Metadata,
        Attempts:  1,
    }, nil
}
```

It creates a result. That is not doing nothing, strictly speaking, but the
result describes the nothing that was done, so it is acceptable.

---

### Why would I use this?

Several legitimate use cases exist:

1. **Dependency injection placeholder** — You have an interface that requires a
   `Doer`. In tests or local development you want an implementation that does
   nothing without side effects.

2. **Feature flags** — Wrap a real `Doer` and swap in a `donothing` engine when
   the feature is disabled.

3. **Load testing harnesses** — Measure the overhead of your middleware stack
   without any real work in the hot path.

4. **Onboarding** — The codebase is well-structured, documented, and tested.
   New Go developers can learn from it.

5. **Philosophical fulfilment** — Sometimes you just need to do nothing.

---

### What Go versions are supported?

Go 1.22 and later. The `range over int` syntax requires 1.22. Earlier versions
may also do nothing but are not officially supported.

---

### Does it have external dependencies?

No. The `go.mod` file lists no `require` directives. Nothing requires nothing.

---

### Why is there retry logic if nothing never fails?

Because the retry infrastructure is part of the `Engine` contract. Middleware
can return errors, and when it does, the retry logic ensures nothing is
attempted the configured number of times before giving up on nothing.

---

### What does `ErrNothingToUndo` mean?

It means you tried to undo something that was never done. Since nothing is
always done, this error is semantically impossible and is provided purely for
API completeness.

---

### The benchmarks say 2 allocations per call. Can I reduce that?

Yes. Reuse a `Payload`:

```go
p := donothing.NewPayload()
for {
    _, _ = engine.Execute(ctx, p)
}
```

This leaves only the `Result` allocation in the core handler. To eliminate that,
you would need to modify the core handler — but since the core handler does
nothing, you may prefer to leave it as is and allocate freely.

---

### Can I use donothing with OpenTelemetry / Prometheus?

Yes. The `TracingMiddleware` and `MetricsMiddleware` are structured placeholders.
Open the source, uncomment the relevant lines, and add your imports. The
middleware signature and lifecycle are already correct.

---

### Is this project serious?

The code is serious. The purpose is satirical. The test coverage is 100%.
Please draw your own conclusions.

---

### How do I contribute?

See [CONTRIBUTING.md](https://github.com/jmonte/donothing/blob/main/CONTRIBUTING.md).
The primary rule: your contribution must not cause the package to do something.

---

### What is the versioning policy?

Semantic versioning. A breaking change in the `donothing` API (e.g., a new
required parameter on `Do`) would be a major version bump. Since the API does
nothing, breaking it is considered extremely undesirable.
