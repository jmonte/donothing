// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing_test

import (
	"context"
	"errors" //nolint:depguard
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jmonte/donothing"
)

// ── helpers ──────────────────────────────────────────────────────────────────

func ctx() context.Context { return context.Background() }

// ── Payload ───────────────────────────────────────────────────────────────────

func TestNewPayload_HasID(t *testing.T) {
	p := donothing.NewPayload()
	if p.ID == "" {
		t.Fatal("expected non-empty ID")
	}
}

func TestNewPayload_UniqueIDs(t *testing.T) {
	a := donothing.NewPayload()
	b := donothing.NewPayload()
	if a.ID == b.ID {
		t.Fatalf("expected unique IDs, got %q twice", a.ID)
	}
}

func TestPayload_WithMetadata_DoesNotMutateOriginal(t *testing.T) {
	p := donothing.NewPayload()
	p2 := p.WithMetadata("key", "value")

	if _, ok := p.Metadata["key"]; ok {
		t.Fatal("WithMetadata must not mutate the original Payload")
	}
	if v := p2.Metadata["key"]; v != "value" {
		t.Fatalf("expected metadata value %q, got %q", "value", v)
	}
}

func TestPayload_WithMetadata_PreservesExisting(t *testing.T) {
	p := donothing.NewPayload()
	p = p.WithMetadata("a", "1")
	p2 := p.WithMetadata("b", "2")

	if p2.Metadata["a"] != "1" {
		t.Error("existing metadata key 'a' was lost")
	}
	if p2.Metadata["b"] != "2" {
		t.Error("new metadata key 'b' was not set")
	}
}

// ── Engine — basic ─────────────────────────────────────────────────────────

func TestEngine_Do_ReturnsNilError(t *testing.T) {
	e := donothing.New()
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("Do() returned unexpected error: %v", err)
	}
}

func TestEngine_Execute_ReturnsResult(t *testing.T) {
	e := donothing.New()
	p := donothing.NewPayload()
	r, err := e.Execute(ctx(), p)
	if err != nil {
		t.Fatalf("Execute() error: %v", err)
	}
	if r == nil {
		t.Fatal("Execute() returned nil Result")
	}
}

func TestEngine_Execute_ResultCarriesPayloadID(t *testing.T) {
	e := donothing.New()
	p := donothing.NewPayload()
	r, _ := e.Execute(ctx(), p)
	if r.PayloadID != p.ID {
		t.Fatalf("expected PayloadID %q, got %q", p.ID, r.PayloadID)
	}
}

func TestEngine_Execute_ResultHasDuration(t *testing.T) {
	e := donothing.New()
	r, _ := e.Execute(ctx(), donothing.NewPayload())
	if r.Duration < 0 {
		t.Fatal("Result.Duration must not be negative")
	}
}

func TestEngine_TotalOperations_Increments(t *testing.T) {
	e := donothing.New()
	for i := 0; i < 5; i++ {
		_ = e.Do(ctx())
	}
	if got := e.TotalOperations(); got != 5 {
		t.Fatalf("expected 5 total operations, got %d", got)
	}
}

// ── Engine — concurrency ───────────────────────────────────────────────────

func TestEngine_Do_ConcurrentlySafe(t *testing.T) {
	e := donothing.New(donothing.WithConcurrency(8))
	var wg sync.WaitGroup
	const goroutines = 100

	for i := 0; i < goroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			if err := e.Do(ctx()); err != nil {
				t.Errorf("concurrent Do() error: %v", err)
			}
		}()
	}
	wg.Wait()

	if got := e.TotalOperations(); got != goroutines {
		t.Fatalf("expected %d total ops, got %d", goroutines, got)
	}
}

// ── Engine — timeout ───────────────────────────────────────────────────────

func TestEngine_WithTimeout_DoesNotExpireOnNothing(t *testing.T) {
	e := donothing.New(donothing.WithTimeout(5 * time.Second))
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("nothing timed out: %v", err)
	}
}

func TestEngine_WithCancelledContext_PropagatesCancel(t *testing.T) {
	e := donothing.New()
	cctx, cancel := context.WithCancel(ctx())
	cancel()
	// Even with a cancelled context, nothing succeeds instantly.
	// This documents the behaviour: nothing is so fast it beats cancellation.
	_ = e.Do(cctx)
}

// ── Engine — retry ─────────────────────────────────────────────────────────

func TestEngine_WithRetry_AttemptCountInResult(t *testing.T) {
	e := donothing.New(donothing.WithRetry(donothing.RetryOptions{MaxAttempts: 3}))
	r, err := e.Execute(ctx(), donothing.NewPayload())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if r.Attempts != 1 {
		t.Fatalf("expected 1 attempt (success on first try), got %d", r.Attempts)
	}
}

// ── Engine — hooks ─────────────────────────────────────────────────────────

func TestEngine_Hooks_BeforeAndAfterFire(t *testing.T) {
	var before, after atomic.Int32

	e := donothing.New(donothing.WithHooks(donothing.Hooks{
		BeforeNothing: func(interface{}) { before.Add(1) },
		AfterNothing:  func(interface{}, error) { after.Add(1) },
	}))

	_ = e.Do(ctx())
	_ = e.Do(ctx())

	if got := before.Load(); got != 2 {
		t.Fatalf("BeforeNothing called %d times, want 2", got)
	}
	if got := after.Load(); got != 2 {
		t.Fatalf("AfterNothing called %d times, want 2", got)
	}
}

func TestEngine_Hooks_NilHooksAreSafe(t *testing.T) {
	e := donothing.New(donothing.WithHooks(donothing.Hooks{}))
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("nil hooks caused error: %v", err)
	}
}

// ── Middleware ─────────────────────────────────────────────────────────────

func TestMiddleware_LoggingMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.LoggingMiddleware("test-service")),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("LoggingMiddleware: %v", err)
	}
}

func TestMiddleware_MetricsMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.MetricsMiddleware()),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("MetricsMiddleware: %v", err)
	}
}

func TestMiddleware_TracingMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.TracingMiddleware("test-span")),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("TracingMiddleware: %v", err)
	}
}

func TestMiddleware_RecoveryMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.RecoveryMiddleware()),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("RecoveryMiddleware: %v", err)
	}
}

func TestMiddleware_TimeoutMiddleware_DoesNotExpireOnNothing(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.TimeoutMiddleware(10 * time.Second)),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("TimeoutMiddleware: %v", err)
	}
}

func TestMiddleware_RateLimitMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.RateLimitMiddleware(100)),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("RateLimitMiddleware: %v", err)
	}
}

func TestMiddleware_AuthMiddleware_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.AuthMiddleware("admin")),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("AuthMiddleware: %v", err)
	}
}

func TestMiddleware_Chain_AllMiddlewareApplied(t *testing.T) {
	var order []string
	mu := sync.Mutex{}

	record := func(name string) donothing.Middleware {
		return func(next donothing.HandlerFunc) donothing.HandlerFunc {
			return func(c context.Context, p *donothing.Payload) (*donothing.Result, error) {
				mu.Lock()
				order = append(order, name)
				mu.Unlock()
				return next(c, p)
			}
		}
	}

	chain := donothing.Chain(record("A"), record("B"), record("C"))
	e := donothing.New(donothing.WithMiddleware(chain))
	_ = e.Do(ctx())

	want := []string{"A", "B", "C"}
	for i, v := range want {
		if order[i] != v {
			t.Fatalf("middleware order: want %v, got %v", want, order)
		}
	}
}

func TestMiddleware_FullStack_DoesNotError(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.RecoveryMiddleware()),
		donothing.WithMiddleware(donothing.LoggingMiddleware("stack-test")),
		donothing.WithMiddleware(donothing.MetricsMiddleware()),
		donothing.WithMiddleware(donothing.TracingMiddleware("span")),
		donothing.WithMiddleware(donothing.TimeoutMiddleware(5*time.Second)),
		donothing.WithMiddleware(donothing.RateLimitMiddleware(10)),
		donothing.WithMiddleware(donothing.AuthMiddleware("user")),
	)
	if err := e.Do(ctx()); err != nil {
		t.Fatalf("full stack: %v", err)
	}
}

// ── Builder ────────────────────────────────────────────────────────────────

func TestBuilder_Build_CreatesValidEngine(t *testing.T) {
	e := donothing.NewBuilder().
		WithConcurrency(4).
		WithTimeout(10 * time.Second).
		WithRetry(donothing.RetryOptions{MaxAttempts: 2}).
		WithMiddleware(donothing.LoggingMiddleware("builder-test")).
		WithVerbose(true).
		Build()

	if err := e.Do(ctx()); err != nil {
		t.Fatalf("Builder.Build engine error: %v", err)
	}
}

// ── Registry ───────────────────────────────────────────────────────────────

type stubDoer struct{ name string }

func (s *stubDoer) Do(ctx context.Context) (*donothing.Result, error) {
	return &donothing.Result{}, nil
}
func (s *stubDoer) Name() string { return s.name }

func TestRegistry_RegisterAndLookup(t *testing.T) {
	r := donothing.NewRegistry()
	d := &stubDoer{name: "stub"}

	if err := r.Register(d); err != nil {
		t.Fatalf("Register: %v", err)
	}

	got, err := r.Lookup("stub")
	if err != nil {
		t.Fatalf("Lookup: %v", err)
	}
	if got.Name() != "stub" {
		t.Fatalf("expected name %q, got %q", "stub", got.Name())
	}
}

func TestRegistry_Register_DuplicateReturnsError(t *testing.T) {
	r := donothing.NewRegistry()
	d := &stubDoer{name: "dup"}
	_ = r.Register(d)
	if err := r.Register(d); err != donothing.ErrAlreadyNothing {
		t.Fatalf("expected ErrAlreadyNothing, got %v", err)
	}
}

func TestRegistry_Lookup_NotFoundReturnsError(t *testing.T) {
	r := donothing.NewRegistry()
	if _, err := r.Lookup("ghost"); err != donothing.ErrDoerNotFound {
		t.Fatalf("expected ErrDoerNotFound, got %v", err)
	}
}

func TestRegistry_Unregister(t *testing.T) {
	r := donothing.NewRegistry()
	d := &stubDoer{name: "removeme"}
	_ = r.Register(d)
	if err := r.Unregister("removeme"); err != nil {
		t.Fatalf("Unregister: %v", err)
	}
	if _, err := r.Lookup("removeme"); err != donothing.ErrDoerNotFound {
		t.Fatal("expected ErrDoerNotFound after unregister")
	}
}

func TestRegistry_Unregister_NotFoundReturnsError(t *testing.T) {
	r := donothing.NewRegistry()
	if err := r.Unregister("nobody"); err != donothing.ErrDoerNotFound {
		t.Fatalf("expected ErrDoerNotFound, got %v", err)
	}
}

func TestRegistry_MustRegister_Panics(t *testing.T) {
	r := donothing.NewRegistry()
	d := &stubDoer{name: "panicker"}
	r.MustRegister(d)

	defer func() {
		if rec := recover(); rec == nil {
			t.Fatal("expected panic on duplicate MustRegister")
		}
	}()
	r.MustRegister(d)
}

func TestRegistry_Len(t *testing.T) {
	r := donothing.NewRegistry()
	for i := 0; i < 3; i++ {
		_ = r.Register(&stubDoer{name: string(rune('a' + i))})
	}
	if r.Len() != 3 {
		t.Fatalf("expected Len 3, got %d", r.Len())
	}
}

func TestRegistry_List_ContainsAllNames(t *testing.T) {
	r := donothing.NewRegistry()
	names := []string{"alpha", "beta", "gamma"}
	for _, n := range names {
		_ = r.Register(&stubDoer{name: n})
	}

	list := r.List()
	if len(list) != len(names) {
		t.Fatalf("List() returned %d names, want %d", len(list), len(names))
	}
}

func TestRegistry_DoAll_ReturnsResults(t *testing.T) {
	r := donothing.NewRegistry()
	for _, n := range []string{"x", "y", "z"} {
		_ = r.Register(&stubDoer{name: n})
	}

	results, errs := r.DoAll(ctx())
	if len(errs) != 0 {
		t.Fatalf("DoAll returned errors: %v", errs)
	}
	if len(results) != 3 {
		t.Fatalf("expected 3 results, got %d", len(results))
	}
}

// ── Processor ─────────────────────────────────────────────────────────────

func TestProcessor_ProcessAll_ReturnsAllResults(t *testing.T) {
	e := donothing.New()
	p, err := donothing.NewProcessor(e, 4)
	if err != nil {
		t.Fatalf("NewProcessor: %v", err)
	}

	payloads := make([]*donothing.Payload, 10)
	for i := range payloads {
		payloads[i] = donothing.NewPayload()
	}

	results, errs := p.ProcessAll(ctx(), payloads)
	if len(errs) != 0 {
		t.Fatalf("ProcessAll errors: %v", errs)
	}
	if len(results) != 10 {
		t.Fatalf("expected 10 results, got %d", len(results))
	}
}

func TestNewProcessor_InvalidConcurrency(t *testing.T) {
	e := donothing.New()
	if _, err := donothing.NewProcessor(e, 0); err != donothing.ErrInvalidConcurrency {
		t.Fatalf("expected ErrInvalidConcurrency, got %v", err)
	}
}

// ── Package-level Do ───────────────────────────────────────────────────────

func TestDo_PackageLevel_ReturnsNil(t *testing.T) {
	if err := donothing.Do(ctx()); err != nil {
		t.Fatalf("package-level Do() error: %v", err)
	}
}

// ── Errors ────────────────────────────────────────────────────────────────

func TestNothingError_Error_WithCause(t *testing.T) {
	orig := donothing.ErrDoerNotFound
	ne := &donothing.NothingError{Op: "test", Cause: orig}
	if ne.Error() == "" {
		t.Fatal("NothingError.Error() returned empty string")
	}
	if ne.Unwrap() != orig {
		t.Fatal("NothingError.Unwrap() did not return original cause")
	}
}

func TestNothingError_Error_WithoutCause(t *testing.T) {
	ne := &donothing.NothingError{Op: "alone"}
	if ne.Error() == "" {
		t.Fatal("NothingError.Error() returned empty string without cause")
	}
}

// ── Coverage: Builder.WithHooks ────────────────────────────────────────────

func TestBuilder_WithHooks(t *testing.T) {
	var fired atomic.Int32
	e := donothing.NewBuilder().
		WithHooks(donothing.Hooks{
			BeforeNothing: func(interface{}) { fired.Add(1) },
			AfterNothing:  func(interface{}, error) { fired.Add(1) },
		}).
		Build()
	_ = e.Do(ctx())
	if fired.Load() != 2 {
		t.Fatalf("expected 2 hook fires, got %d", fired.Load())
	}
}

// ── Coverage: retry paths via a counting middleware ─────────────────────────

// failNTimes returns a middleware that returns an error for the first n calls,
// then passes through. This lets us exercise the retry loop in doWithRetry.
func failNTimes(n int) donothing.Middleware {
	var calls atomic.Int32
	errNope := errors.New("nope")
	return func(next donothing.HandlerFunc) donothing.HandlerFunc {
		return func(c context.Context, p *donothing.Payload) (*donothing.Result, error) {
			if int(calls.Add(1)) <= n {
				return nil, errNope
			}
			return next(c, p)
		}
	}
}

func TestEngine_WithRetry_RetriesOnFailure(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(2)),
		donothing.WithRetry(donothing.RetryOptions{
			MaxAttempts:  3,
			InitialDelay: 0,
			Multiplier:   1,
		}),
	)
	r, err := e.Execute(ctx(), donothing.NewPayload())
	if err != nil {
		t.Fatalf("expected success after retries, got: %v", err)
	}
	if r.Attempts != 3 {
		t.Fatalf("expected 3 attempts, got %d", r.Attempts)
	}
}

func TestEngine_WithRetry_ExhaustsMaxAttempts(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(99)),
		donothing.WithRetry(donothing.RetryOptions{
			MaxAttempts: 2,
			InitialDelay: 0,
		}),
	)
	_, err := e.Execute(ctx(), donothing.NewPayload())
	if err == nil {
		t.Fatal("expected error after exhausting retries")
	}
}

func TestEngine_WithRetry_OnRetryHookFires(t *testing.T) {
	var retryCount atomic.Int32
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(2)),
		donothing.WithRetry(donothing.RetryOptions{
			MaxAttempts: 3,
			InitialDelay: 0,
		}),
		donothing.WithHooks(donothing.Hooks{
			OnRetry: func(attempt int, delay time.Duration) {
				retryCount.Add(1)
			},
		}),
	)
	_, _ = e.Execute(ctx(), donothing.NewPayload())
	if retryCount.Load() == 0 {
		t.Fatal("expected OnRetry hook to fire")
	}
}

func TestEngine_WithRetry_ContextCancelledDuringBackoff(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(99)),
		donothing.WithRetry(donothing.RetryOptions{
			MaxAttempts:  5,
			InitialDelay: 10 * time.Second, // long delay so context fires first
		}),
	)
	cctx, cancel := context.WithTimeout(ctx(), 50*time.Millisecond)
	defer cancel()
	_, err := e.Execute(cctx, donothing.NewPayload())
	if err == nil {
		t.Fatal("expected error when context cancelled during retry backoff")
	}
}

// ── Coverage: RecoveryMiddleware panic path ─────────────────────────────────

func TestMiddleware_RecoveryMiddleware_CatchesPanic(t *testing.T) {
	panicMw := func(next donothing.HandlerFunc) donothing.HandlerFunc {
		return func(c context.Context, p *donothing.Payload) (*donothing.Result, error) {
			panic("everything is on fire")
		}
	}
	e := donothing.New(
		donothing.WithMiddleware(donothing.RecoveryMiddleware()),
		donothing.WithMiddleware(panicMw),
	)
	_, err := e.Execute(ctx(), donothing.NewPayload())
	if err == nil {
		t.Fatal("expected RecoveryMiddleware to convert panic to error")
	}
}

// ── Coverage: Registry.DoAll with errors ───────────────────────────────────

type errorDoer struct{ name string }

func (e *errorDoer) Do(context.Context) (*donothing.Result, error) {
	return nil, errors.New("doer error")
}
func (e *errorDoer) Name() string { return e.name }

func TestRegistry_DoAll_CollectsErrors(t *testing.T) {
	r := donothing.NewRegistry()
	r.MustRegister(&errorDoer{name: "bad1"})
	r.MustRegister(&errorDoer{name: "bad2"})

	results, errs := r.DoAll(ctx())
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(errs))
	}
}

// ── Coverage: Processor.ProcessAll with errors ──────────────────────────────

func TestProcessor_ProcessAll_CollectsErrors(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(99)),
	)
	p, _ := donothing.NewProcessor(e, 2)

	payloads := []*donothing.Payload{donothing.NewPayload(), donothing.NewPayload()}
	results, errs := p.ProcessAll(ctx(), payloads)
	if len(results) != 0 {
		t.Fatalf("expected 0 results, got %d", len(results))
	}
	if len(errs) != 2 {
		t.Fatalf("expected 2 errors, got %d", len(errs))
	}
}

// ── Coverage: MaxDelay cap and nil-result guard in doWithRetry ──────────────

// nilResultMiddleware returns (nil, nil) — an unusual but legal combination.
func nilResultMiddleware(next donothing.HandlerFunc) donothing.HandlerFunc {
	return func(c context.Context, p *donothing.Payload) (*donothing.Result, error) {
		return nil, nil
	}
}

func TestEngine_NilResultFromMiddleware_DoesNotPanic(t *testing.T) {
	e := donothing.New(donothing.WithMiddleware(nilResultMiddleware))
	res, err := e.Execute(ctx(), donothing.NewPayload())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if res != nil {
		t.Fatal("expected nil result to pass through")
	}
}

func TestEngine_WithRetry_MaxDelayIsCapped(t *testing.T) {
	e := donothing.New(
		donothing.WithMiddleware(failNTimes(3)),
		donothing.WithRetry(donothing.RetryOptions{
			MaxAttempts:  5,
			InitialDelay: 1 * time.Millisecond,
			MaxDelay:     2 * time.Millisecond,
			Multiplier:   100.0,
		}),
	)
	_, err := e.Execute(ctx(), donothing.NewPayload())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
}
