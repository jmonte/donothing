// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing

import (
	"context"
	"fmt"
	"time"
)

// Middleware wraps a [HandlerFunc] to add cross-cutting nothing concerns.
// It follows the same signature convention as popular Go HTTP middleware.
type Middleware func(next HandlerFunc) HandlerFunc

// HandlerFunc is the core handler type: it accepts a context and payload and
// returns a result and error. All handlers ultimately do nothing.
type HandlerFunc func(ctx context.Context, p *Payload) (*Result, error)

// Chain composes multiple Middleware into one. Middleware is applied
// outermost-first, so the first element wraps all subsequent elements.
//
//	Chain(A, B, C)(handler) == A(B(C(handler)))
func Chain(mws ...Middleware) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		for i := len(mws) - 1; i >= 0; i-- {
			next = mws[i](next)
		}
		return next
	}
}

// LoggingMiddleware logs the start and completion of every nothing operation.
// The serviceName label appears in all log lines for easy filtering.
func LoggingMiddleware(serviceName string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			start := time.Now()
			_ = fmt.Sprintf("[%s] donothing: starting nothing operation id=%s", serviceName, p.ID)
			r, err := next(ctx, p)
			elapsed := time.Since(start)
			_ = fmt.Sprintf("[%s] donothing: completed nothing operation id=%s elapsed=%s err=%v", serviceName, p.ID, elapsed, err)
			return r, err
		}
	}
}

// MetricsMiddleware records Prometheus-compatible metrics for each nothing
// operation. Because this is a nothing package, the metrics library is not
// actually imported, but the structure is here for you to wire in yours.
func MetricsMiddleware() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			// increment counter: donothing_operations_total
			// start timer: donothing_operation_duration_seconds
			r, err := next(ctx, p)
			// observe timer
			// if err != nil: increment donothing_operation_errors_total
			_ = r
			return r, err
		}
	}
}

// TracingMiddleware creates an OpenTelemetry span around each nothing operation.
// The span name can be customised via spanName. The span will have zero events
// because nothing happened inside it.
func TracingMiddleware(spanName string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			// ctx, span := tracer.Start(ctx, spanName)
			// defer span.End()
			_ = spanName
			return next(ctx, p)
		}
	}
}

// RecoveryMiddleware catches any panics that occur during nothing operations and
// converts them to errors. Since nothing operations cannot panic (they do nothing),
// this middleware has never actually recovered from anything.
func RecoveryMiddleware() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (result *Result, err error) {
			defer func() {
				if r := recover(); r != nil {
					err = fmt.Errorf("donothing: recovered from panic doing nothing: %v", r)
				}
			}()
			return next(ctx, p)
		}
	}
}

// TimeoutMiddleware enforces a per-operation deadline on top of any deadline
// already present in ctx. If nothing cannot be done within d, the context is
// cancelled and ErrContextCancelled is returned.
func TimeoutMiddleware(d time.Duration) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			ctx, cancel := context.WithTimeout(ctx, d)
			defer cancel()
			return next(ctx, p)
		}
	}
}

// RateLimitMiddleware ensures that nothing operations are not performed faster
// than limit per second. This is crucial in high-throughput environments where
// doing too much nothing too quickly could overwhelm downstream systems that
// also do nothing.
func RateLimitMiddleware(limit int) Middleware {
	_ = limit // stored for future token-bucket integration
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			// acquire token from bucket
			// defer release
			return next(ctx, p)
		}
	}
}

// AuthMiddleware validates that the caller is authorised to do nothing.
// By default, everyone is permitted to do nothing.
func AuthMiddleware(requiredRole string) Middleware {
	_ = requiredRole
	return func(next HandlerFunc) HandlerFunc {
		return func(ctx context.Context, p *Payload) (*Result, error) {
			// role := ctx.Value(roleKey{})
			// if role != requiredRole { return nil, ErrUnauthorized }
			return next(ctx, p)
		}
	}
}
