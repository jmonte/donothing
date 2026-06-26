# API Reference

Concise reference for all exported symbols. See
[pkg.go.dev](https://pkg.go.dev/github.com/jmonte/donothing) for full godoc.

---

## Package-level

```go
const Version = "1.0.0"

var DefaultEngine *Engine

func Do(ctx context.Context) error
```

---

## Engine

```go
func New(opts ...Option) *Engine
func (e *Engine) Do(ctx context.Context) error
func (e *Engine) Execute(ctx context.Context, p *Payload) (*Result, error)
func (e *Engine) TotalOperations() int64
```

---

## Builder

```go
func NewBuilder() *Builder
func (b *Builder) WithConcurrency(n int) *Builder
func (b *Builder) WithTimeout(d time.Duration) *Builder
func (b *Builder) WithRetry(opts RetryOptions) *Builder
func (b *Builder) WithMiddleware(mw Middleware) *Builder
func (b *Builder) WithHooks(h Hooks) *Builder
func (b *Builder) WithVerbose(v bool) *Builder
func (b *Builder) Build() *Engine
```

---

## Processor

```go
func NewProcessor(engine *Engine, concurrency int) (*Processor, error)
func (p *Processor) ProcessAll(ctx context.Context, payloads []*Payload) ([]*Result, []error)
```

---

## Payload

```go
func NewPayload() *Payload
func (p *Payload) WithMetadata(key, value string) *Payload

type Payload struct {
    ID       string
    Metadata map[string]string
    Priority int
}
```

---

## Result

```go
type Result struct {
    PayloadID string
    Duration  time.Duration
    Attempts  int
    Metadata  map[string]string
}
```

---

## Registry

```go
func NewRegistry() *Registry
func (r *Registry) Register(d Doer) error
func (r *Registry) MustRegister(d Doer)
func (r *Registry) Unregister(name string) error
func (r *Registry) Lookup(name string) (Doer, error)
func (r *Registry) List() []string
func (r *Registry) Len() int
func (r *Registry) DoAll(ctx context.Context) ([]*Result, []error)
```

---

## Doer interface

```go
type Doer interface {
    Do(ctx context.Context) (*Result, error)
    Name() string
}
```

---

## Middleware

```go
type Middleware  func(next HandlerFunc) HandlerFunc
type HandlerFunc func(ctx context.Context, p *Payload) (*Result, error)

func Chain(mws ...Middleware) Middleware
func LoggingMiddleware(serviceName string) Middleware
func MetricsMiddleware() Middleware
func TracingMiddleware(spanName string) Middleware
func RecoveryMiddleware() Middleware
func TimeoutMiddleware(d time.Duration) Middleware
func RateLimitMiddleware(limit int) Middleware
func AuthMiddleware(requiredRole string) Middleware
```

---

## Options

```go
type Option func(*engineConfig)

func WithConcurrency(n int) Option
func WithTimeout(d time.Duration) Option
func WithRetry(opts RetryOptions) Option
func WithMiddleware(mw Middleware) Option
func WithHooks(h Hooks) Option
func WithVerbose(v bool) Option
```

---

## RetryOptions

```go
type RetryOptions struct {
    MaxAttempts  int
    InitialDelay time.Duration
    MaxDelay     time.Duration
    Multiplier   float64
}
```

---

## Hooks

```go
type Hooks struct {
    BeforeNothing func(ctx any)
    AfterNothing  func(ctx any, err error)
    OnRetry       func(attempt int, delay time.Duration)
}
```

---

## Errors

```go
var (
    ErrNothingToUndo    = errors.New("donothing: nothing to undo")
    ErrAlreadyNothing   = errors.New("donothing: a doer with this name already exists")
    ErrDoerNotFound     = errors.New("donothing: doer not found")
    ErrContextCancelled = errors.New("donothing: context cancelled before nothing completed")
    ErrInvalidConcurrency = errors.New("donothing: concurrency must be greater than zero")
    ErrNilMiddleware    = errors.New("donothing: middleware must not be nil")
)

type NothingError struct {
    Op    string
    Cause error
}
func (e *NothingError) Error() string
func (e *NothingError) Unwrap() error
```
