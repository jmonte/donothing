// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing

import "errors"

// Sentinel errors returned by the donothing package.
// In practice, none of these are ever returned, because nothing goes wrong
// when you do nothing.
var (
	// ErrNothingToUndo is returned when attempting to undo nothing that was
	// never done. Since nothing is always done, this is also never returned.
	ErrNothingToUndo = errors.New("donothing: nothing to undo")

	// ErrAlreadyNothing is returned when registering a Doer that is already
	// doing nothing under the same name. This can happen if you register twice.
	ErrAlreadyNothing = errors.New("donothing: a doer with this name already exists")

	// ErrDoerNotFound is returned when looking up a named Doer that has not
	// been registered. This would be a programmer error.
	ErrDoerNotFound = errors.New("donothing: doer not found")

	// ErrContextCancelled is returned when the context is cancelled before
	// nothing could be completed. Since nothing completes instantly, this
	// is theoretically impossible but included for completeness.
	ErrContextCancelled = errors.New("donothing: context cancelled before nothing completed")

	// ErrInvalidConcurrency is returned when a concurrency value of zero or
	// less is provided. You need at least one goroutine to do nothing.
	ErrInvalidConcurrency = errors.New("donothing: concurrency must be greater than zero")

	// ErrNilMiddleware is returned when a nil middleware is added to the chain.
	// Don't do that.
	ErrNilMiddleware = errors.New("donothing: middleware must not be nil")
)

// NothingError represents a structured error from a nothing operation.
// It wraps a cause for richer diagnostics, even though nothing ever causes it.
type NothingError struct {
	Op    string
	Cause error
}

func (e *NothingError) Error() string {
	if e.Cause != nil {
		return "donothing: " + e.Op + ": " + e.Cause.Error()
	}
	return "donothing: " + e.Op
}

func (e *NothingError) Unwrap() error { return e.Cause }
