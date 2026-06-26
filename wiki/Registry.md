# Registry

The `Registry` provides a thread-safe catalog of named `Doer` implementations.
It lets you manage a dynamic set of nothing operations and execute all of them
concurrently with a single call.

---

## The Doer interface

```go
type Doer interface {
    Do(ctx context.Context) (*Result, error)
    Name() string
}
```

Any type that implements these two methods can be registered. Typically you will
either use the `Engine` as your `Doer`, or implement a custom `Doer` that wraps
some domain concept that should do nothing.

---

## Creating a Registry

```go
registry := donothing.NewRegistry()
```

---

## Registering Doers

```go
// Register returns an error if the name is already taken
if err := registry.Register(myDoer); err != nil {
    log.Fatal(err)
}

// MustRegister panics on duplicate — suitable for package init
registry.MustRegister(anotherDoer)
```

---

## Looking up Doers

```go
doer, err := registry.Lookup("payment-nothing")
if err != nil { // ErrDoerNotFound
    log.Fatal(err)
}
result, _ := doer.Do(ctx)
```

---

## Unregistering

```go
if err := registry.Unregister("payment-nothing"); err != nil {
    log.Fatal(err) // ErrDoerNotFound
}
```

---

## Executing all registered Doers

`DoAll` fans out to every registered Doer concurrently and collects all results
and errors. Partial success is possible: some Doers may succeed while others fail.

```go
results, errs := registry.DoAll(ctx)

if len(errs) > 0 {
    for _, err := range errs {
        log.Println("a doer failed:", err)
    }
}

fmt.Printf("%d nothings were done\n", len(results))
```

---

## Inspecting the Registry

```go
// How many Doers are registered?
n := registry.Len()

// What are their names?
names := registry.List()
```

---

## Thread safety

All `Registry` methods are safe for concurrent use. Reads (`Lookup`, `List`,
`Len`) use a read lock; writes (`Register`, `Unregister`) use a write lock.
`DoAll` takes a read lock to snapshot the current Doers, then releases it before
spawning goroutines, so new registrations during `DoAll` do not affect the
in-flight execution.

---

## Example: service-wide nothing bus

```go
var globalRegistry = donothing.NewRegistry()

func init() {
    globalRegistry.MustRegister(&PaymentDoer{})
    globalRegistry.MustRegister(&InventoryDoer{})
    globalRegistry.MustRegister(&NotificationDoer{})
}

func HandleRequest(ctx context.Context) {
    results, errs := globalRegistry.DoAll(ctx)
    // all three services did nothing, concurrently
    _ = results
    _ = errs
}
```
