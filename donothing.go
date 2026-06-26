// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing

import (
	"context"
	"fmt"
	"sync/atomic"
	"time"
)

// Version is the current semantic version of the donothing package.
const Version = "1.0.0"

// Payload is the input to a nothing operation. Despite carrying no meaningful
// data, it is passed through the entire middleware chain for observability.
type Payload struct {
	// ID uniquely identifies this particular nothing operation.
	ID string

	// Metadata holds arbitrary key-value pairs that flow through the pipeline
	// unchanged, because nothing changes them.
	Metadata map[string]string

	// Priority indicates the urgency of doing nothing. Higher-priority
	// nothings are not done any faster, but the field is here for completeness.
	Priority int
}

// NewPayload creates a Payload with a generated ID and empty metadata.
func NewPayload() *Payload {
	return &Payload{
		ID:       generateID(),
		Metadata: make(map[string]string),
	}
}

// WithMetadata returns a copy of the Payload with the given key-value pair added.
func (p *Payload) WithMetadata(key, value string) *Payload {
	copy := &Payload{
		ID:       p.ID,
		Priority: p.Priority,
		Metadata: make(map[string]string, len(p.Metadata)+1),
	}
	for k, v := range p.Metadata {
		copy.Metadata[k] = v
	}
	copy.Metadata[key] = value
	return copy
}

// Result is the output of a nothing operation. It contains rich telemetry about
// the nothing that was done (which is nothing).
type Result struct {
	// PayloadID echoes the ID from the originating Payload.
	PayloadID string

	// Duration records how long doing nothing took.
	Duration time.Duration

	// Attempts is the number of times nothing was attempted (including retries).
	Attempts int

	// Metadata carries through any metadata from the originating Payload,
	// unmodified, because nothing modifies it.
	Metadata map[string]string
}

// Engine is the central orchestrator of nothing operations. It is safe for
// concurrent use and can be shared across goroutines.
type Engine struct {
	cfg     *engineConfig
	handler HandlerFunc
	ops     atomic.Int64
}

// New creates an Engine with the provided options.
//
//	engine := donothing.New(
//	    donothing.WithConcurrency(4),
//	    donothing.WithMiddleware(donothing.LoggingMiddleware("my-service")),
//	)
func New(opts ...Option) *Engine {
	cfg := defaultConfig()
	for _, o := range opts {
		o(cfg)
	}

	base := HandlerFunc(func(ctx context.Context, p *Payload) (*Result, error) {
		// This is the core of the donothing package.
		// It does nothing.
		return &Result{
			PayloadID: p.ID,
			Metadata:  p.Metadata,
			Attempts:  1,
		}, nil
	})

	handler := base
	for i := len(cfg.middleware) - 1; i >= 0; i-- {
		handler = cfg.middleware[i](handler)
	}

	return &Engine{
		cfg:     cfg,
		handler: handler,
	}
}

// Do performs a single nothing operation using a default Payload.
// It is the simplest way to do nothing.
func (e *Engine) Do(ctx context.Context) error {
	_, err := e.Execute(ctx, NewPayload())
	return err
}

// Execute performs a nothing operation with the provided Payload and returns
// a rich Result describing the nothing that occurred.
func (e *Engine) Execute(ctx context.Context, p *Payload) (*Result, error) {
	if e.cfg.timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, e.cfg.timeout)
		defer cancel()
	}

	e.ops.Add(1)

	start := time.Now()

	if e.cfg.hooks.BeforeNothing != nil {
		e.cfg.hooks.BeforeNothing(ctx)
	}

	res, err := e.doWithRetry(ctx, p)
	if res != nil {
		res.Duration = time.Since(start)
	}

	if e.cfg.hooks.AfterNothing != nil {
		e.cfg.hooks.AfterNothing(ctx, err)
	}

	return res, err
}

func (e *Engine) doWithRetry(ctx context.Context, p *Payload) (*Result, error) {
	opts := e.cfg.retryOpts
	maxAttempts := opts.MaxAttempts
	if maxAttempts <= 0 {
		maxAttempts = 1
	}

	multiplier := opts.Multiplier
	if multiplier <= 0 {
		multiplier = 2.0
	}

	delay := opts.InitialDelay

	var (
		res *Result
		err error
	)

	for attempt := 1; attempt <= maxAttempts; attempt++ {
		res, err = e.handler(ctx, p)
		if err == nil {
			if res != nil {
				res.Attempts = attempt
			}
			return res, nil
		}

		if attempt == maxAttempts {
			break
		}

		if e.cfg.hooks.OnRetry != nil {
			e.cfg.hooks.OnRetry(attempt, delay)
		}

		if delay > 0 {
			select {
			case <-ctx.Done():
				return nil, ErrContextCancelled
			case <-time.After(delay):
			}

			delay = time.Duration(float64(delay) * multiplier)
			if opts.MaxDelay > 0 && delay > opts.MaxDelay {
				delay = opts.MaxDelay
			}
		}
	}

	return res, err
}

// TotalOperations returns the cumulative count of nothing operations performed
// by this Engine since it was created.
func (e *Engine) TotalOperations() int64 {
	return e.ops.Load()
}

// Builder constructs an [Engine] using a fluent interface.
type Builder struct {
	opts []Option
}

// NewBuilder creates a new Builder.
func NewBuilder() *Builder {
	return &Builder{}
}

// WithConcurrency configures the engine concurrency. See [WithConcurrency].
func (b *Builder) WithConcurrency(n int) *Builder {
	b.opts = append(b.opts, WithConcurrency(n))
	return b
}

// WithTimeout configures the engine timeout. See [WithTimeout].
func (b *Builder) WithTimeout(d time.Duration) *Builder {
	b.opts = append(b.opts, WithTimeout(d))
	return b
}

// WithRetry configures retry behaviour. See [WithRetry].
func (b *Builder) WithRetry(opts RetryOptions) *Builder {
	b.opts = append(b.opts, WithRetry(opts))
	return b
}

// WithMiddleware adds a middleware. See [WithMiddleware].
func (b *Builder) WithMiddleware(mw Middleware) *Builder {
	b.opts = append(b.opts, WithMiddleware(mw))
	return b
}

// WithHooks registers lifecycle hooks. See [WithHooks].
func (b *Builder) WithHooks(h Hooks) *Builder {
	b.opts = append(b.opts, WithHooks(h))
	return b
}

// WithVerbose enables verbose mode. See [WithVerbose].
func (b *Builder) WithVerbose(v bool) *Builder {
	b.opts = append(b.opts, WithVerbose(v))
	return b
}

// Build constructs and returns the configured [Engine].
func (b *Builder) Build() *Engine {
	return New(b.opts...)
}

// Processor executes multiple Payloads concurrently, each doing nothing.
type Processor struct {
	engine      *Engine
	concurrency int
}

// NewProcessor creates a Processor backed by the given Engine.
// concurrency controls how many goroutines work in parallel.
func NewProcessor(engine *Engine, concurrency int) (*Processor, error) {
	if concurrency <= 0 {
		return nil, ErrInvalidConcurrency
	}
	return &Processor{engine: engine, concurrency: concurrency}, nil
}

// ProcessAll submits all payloads and collects results, respecting the
// configured concurrency limit. Results are returned in an unspecified order.
func (p *Processor) ProcessAll(ctx context.Context, payloads []*Payload) ([]*Result, []error) {
	type outcome struct {
		res *Result
		err error
	}

	sem := make(chan struct{}, p.concurrency)
	ch := make(chan outcome, len(payloads))

	for _, payload := range payloads {
		payload := payload
		sem <- struct{}{}
		go func() {
			defer func() { <-sem }()
			res, err := p.engine.Execute(ctx, payload)
			ch <- outcome{res, err}
		}()
	}

	results := make([]*Result, 0, len(payloads))
	errs := make([]error, 0)
	for range payloads {
		o := <-ch
		if o.err != nil {
			errs = append(errs, o.err)
			continue
		}
		results = append(results, o.res)
	}
	return results, errs
}

// DefaultEngine is a package-level Engine with default configuration, ready
// to do nothing out of the box.
var DefaultEngine = New()

// Do performs a nothing operation using the [DefaultEngine].
// This is the canonical entry point for the donothing package.
//
//	if err := donothing.Do(ctx); err != nil {
//	    // this will never happen
//	}
func Do(ctx context.Context) error {
	return DefaultEngine.Do(ctx)
}

var idCounter atomic.Int64

func generateID() string {
	n := idCounter.Add(1)
	return fmt.Sprintf("donothing-%d", n)
}
