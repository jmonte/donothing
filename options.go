// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing

import "time"

// Option configures an [Engine] via the functional options pattern.
// Apply options using [New] or [NewBuilder].
type Option func(*engineConfig)

type engineConfig struct {
	concurrency int
	timeout     time.Duration
	retryOpts   RetryOptions
	middleware  []Middleware
	hooks       Hooks
	verbose     bool
}

func defaultConfig() *engineConfig {
	return &engineConfig{
		concurrency: 1,
		timeout:     0, // no timeout by default
	}
}

// WithConcurrency sets the number of goroutines used to do nothing in parallel.
// Defaults to 1. Must be greater than zero.
//
// Higher values allow more things to be not done simultaneously.
func WithConcurrency(n int) Option {
	return func(c *engineConfig) {
		c.concurrency = n
	}
}

// WithTimeout sets a deadline on doing nothing. If nothing cannot be completed
// within the duration, [ErrContextCancelled] is returned. In practice, nothing
// always completes before any timeout, so this option exists purely for
// operational symmetry with real workloads.
func WithTimeout(d time.Duration) Option {
	return func(c *engineConfig) {
		c.timeout = d
	}
}

// WithRetry configures retry behaviour for nothing operations. Each retry will
// also do nothing, but with exponential backoff.
func WithRetry(opts RetryOptions) Option {
	return func(c *engineConfig) {
		c.retryOpts = opts
	}
}

// WithMiddleware appends a [Middleware] to the execution chain. Middleware is
// applied in the order it is added and wraps each nothing operation.
func WithMiddleware(mw Middleware) Option {
	return func(c *engineConfig) {
		c.middleware = append(c.middleware, mw)
	}
}

// WithHooks registers lifecycle [Hooks] that fire around nothing operations.
func WithHooks(h Hooks) Option {
	return func(c *engineConfig) {
		c.hooks = h
	}
}

// WithVerbose enables verbose logging of all nothing operations. This is
// useful for debugging, though since nothing happens there is little to log.
func WithVerbose(v bool) Option {
	return func(c *engineConfig) {
		c.verbose = v
	}
}

// RetryOptions configures exponential-backoff retry behaviour.
type RetryOptions struct {
	// MaxAttempts is the total number of nothing attempts (including the first).
	// Zero means no retries.
	MaxAttempts int

	// InitialDelay is the wait duration before the first retry.
	InitialDelay time.Duration

	// MaxDelay caps the delay between retries.
	MaxDelay time.Duration

	// Multiplier grows the delay on each attempt. Defaults to 2.0.
	Multiplier float64
}

// Hooks are optional lifecycle callbacks invoked around nothing operations.
// Any nil hook is silently skipped.
type Hooks struct {
	// BeforeNothing is called immediately before nothing is done.
	BeforeNothing func(ctx interface{})

	// AfterNothing is called immediately after nothing was done.
	AfterNothing func(ctx interface{}, err error)

	// OnRetry is called before each retry attempt.
	OnRetry func(attempt int, delay time.Duration)
}
