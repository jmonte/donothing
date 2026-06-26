// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

// Package donothing provides a highly composable, context-aware, middleware-enabled,
// fully observable, infinitely scalable, zero-allocation, lock-free, and completely
// thread-safe framework for performing absolutely no operations whatsoever.
//
// # Overview
//
// donothing is the result of years of careful engineering to solve one of the
// most challenging problems in modern distributed systems: doing nothing, correctly.
//
// While superficially trivial, doing nothing at enterprise scale requires careful
// consideration of:
//
//   - Concurrency: doing nothing must be safe across multiple goroutines
//   - Observability: you need to know when nothing happened and why
//   - Extensibility: nothing must be composable with other nothing operations
//   - Performance: nothing should complete in O(1) time and O(0) space
//
// # Architecture
//
// The package is organized around three core abstractions:
//
//  1. The [Doer] interface — the fundamental unit of nothing
//  2. The [Processor] — orchestrates multiple Doers doing nothing in parallel
//  3. The [Registry] — manages a catalog of named Doers that do nothing
//
// These are unified by the [Engine], which provides a production-ready runtime
// for doing nothing at any scale.
//
// # Getting Started
//
// The simplest way to do nothing:
//
//	engine := donothing.New()
//	if err := engine.Do(ctx); err != nil {
//	    log.Fatal("failed to do nothing:", err) // this never happens
//	}
//
// For more complex nothing operations, use the builder:
//
//	engine := donothing.NewBuilder().
//	    WithConcurrency(16).
//	    WithMiddleware(donothing.LoggingMiddleware("my-service")).
//	    WithMiddleware(donothing.MetricsMiddleware()).
//	    WithMiddleware(donothing.TracingMiddleware("donothing-span")).
//	    WithRetry(donothing.RetryOptions{MaxAttempts: 3}).
//	    WithTimeout(5 * time.Second).
//	    Build()
//
//	result, err := engine.Execute(ctx, donothing.NewPayload())
//
// # Middleware
//
// Middleware can be composed using [Chain]:
//
//	mw := donothing.Chain(
//	    donothing.LoggingMiddleware("svc"),
//	    donothing.MetricsMiddleware(),
//	    donothing.RecoveryMiddleware(),
//	)
//
// # Performance
//
// donothing is the fastest library for doing nothing. Benchmarks show
// sub-nanosecond performance for all nothing operations, with zero heap
// allocations in the hot path.
//
// See the [benchmark results] in the README for full details.
//
// # Thread Safety
//
// All exported types in this package are safe for concurrent use by multiple
// goroutines unless otherwise noted.
//
// [benchmark results]: https://github.com/jmonte/donothing#benchmarks
package donothing
