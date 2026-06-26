// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing

import (
	"context"
	"sync"
)

// Doer is the fundamental interface for doing nothing. Any type that implements
// Do can participate in the donothing ecosystem.
type Doer interface {
	// Do performs a nothing operation within the given context and returns
	// a Result. Do must be safe for concurrent use by multiple goroutines.
	Do(ctx context.Context) (*Result, error)

	// Name returns a unique identifier for this Doer. Names are used for
	// logging, metrics, and registry lookups.
	Name() string
}

// Registry is a thread-safe catalog of named [Doer] implementations. It allows
// dynamic composition of nothing operations at runtime.
type Registry struct {
	mu    sync.RWMutex
	doers map[string]Doer
}

// NewRegistry creates an empty, ready-to-use Registry.
func NewRegistry() *Registry {
	return &Registry{
		doers: make(map[string]Doer),
	}
}

// Register adds a Doer to the registry. Returns [ErrAlreadyNothing] if a Doer
// with the same name has already been registered.
func (r *Registry) Register(d Doer) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.doers[d.Name()]; exists {
		return ErrAlreadyNothing
	}
	r.doers[d.Name()] = d
	return nil
}

// MustRegister is like Register but panics on error. Useful for package-level
// init blocks where a duplicate registration is a programming error.
func (r *Registry) MustRegister(d Doer) {
	if err := r.Register(d); err != nil {
		panic(err)
	}
}

// Unregister removes a Doer by name. Returns [ErrDoerNotFound] if it does not exist.
func (r *Registry) Unregister(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()

	if _, exists := r.doers[name]; !exists {
		return ErrDoerNotFound
	}
	delete(r.doers, name)
	return nil
}

// Lookup retrieves a Doer by name. Returns [ErrDoerNotFound] if it does not exist.
func (r *Registry) Lookup(name string) (Doer, error) {
	r.mu.RLock()
	defer r.mu.RUnlock()

	d, ok := r.doers[name]
	if !ok {
		return nil, ErrDoerNotFound
	}
	return d, nil
}

// List returns the names of all registered Doers in an unspecified order.
func (r *Registry) List() []string {
	r.mu.RLock()
	defer r.mu.RUnlock()

	names := make([]string, 0, len(r.doers))
	for name := range r.doers {
		names = append(names, name)
	}
	return names
}

// Len returns the number of registered Doers.
func (r *Registry) Len() int {
	r.mu.RLock()
	defer r.mu.RUnlock()
	return len(r.doers)
}

// DoAll invokes Do on every registered Doer concurrently and collects results.
// All errors are returned; a partial success is possible.
func (r *Registry) DoAll(ctx context.Context) ([]*Result, []error) {
	r.mu.RLock()
	snapshot := make([]Doer, 0, len(r.doers))
	for _, d := range r.doers {
		snapshot = append(snapshot, d)
	}
	r.mu.RUnlock()

	type outcome struct {
		res *Result
		err error
	}

	ch := make(chan outcome, len(snapshot))
	for _, d := range snapshot {
		d := d
		go func() {
			res, err := d.Do(ctx)
			ch <- outcome{res, err}
		}()
	}

	results := make([]*Result, 0, len(snapshot))
	errs := make([]error, 0)
	for range snapshot {
		o := <-ch
		if o.err != nil {
			errs = append(errs, o.err)
			continue
		}
		results = append(results, o.res)
	}
	return results, errs
}
