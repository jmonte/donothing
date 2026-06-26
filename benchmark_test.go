// Copyright (c) 2024 jmonte. All rights reserved.
// Use of this source code is governed by the MIT License
// found in the LICENSE file.

package donothing_test

import (
	"context"
	"testing"
	"time"

	"github.com/jmonte/donothing"
)

// BenchmarkDo measures the overhead of doing nothing.
func BenchmarkDo(b *testing.B) {
	e := donothing.New()
	c := ctx()
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = e.Do(c)
	}
}

// BenchmarkExecute measures Execute with a pre-built Payload.
func BenchmarkExecute(b *testing.B) {
	e := donothing.New()
	p := donothing.NewPayload()
	c := ctx()
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = e.Execute(c, p)
	}
}

// BenchmarkDo_WithFullMiddlewareStack measures nothing under a full
// production-style middleware stack.
func BenchmarkDo_WithFullMiddlewareStack(b *testing.B) {
	e := donothing.New(
		donothing.WithMiddleware(donothing.RecoveryMiddleware()),
		donothing.WithMiddleware(donothing.LoggingMiddleware("bench")),
		donothing.WithMiddleware(donothing.MetricsMiddleware()),
		donothing.WithMiddleware(donothing.TracingMiddleware("bench-span")),
		donothing.WithMiddleware(donothing.TimeoutMiddleware(10*time.Second)),
	)
	c := ctx()
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_ = e.Do(c)
	}
}

// BenchmarkDo_Parallel measures concurrent nothing throughput.
func BenchmarkDo_Parallel(b *testing.B) {
	e := donothing.New(donothing.WithConcurrency(8))
	c := ctx()
	b.ResetTimer()
	b.ReportAllocs()

	b.RunParallel(func(pb *testing.PB) {
		for pb.Next() {
			_ = e.Do(c)
		}
	})
}

// BenchmarkProcessor_ProcessAll benchmarks batch nothing.
func BenchmarkProcessor_ProcessAll(b *testing.B) {
	e := donothing.New()
	p, _ := donothing.NewProcessor(e, 8)
	c := ctx()

	payloads := make([]*donothing.Payload, 100)
	for i := range payloads {
		payloads[i] = donothing.NewPayload()
	}
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = p.ProcessAll(c, payloads)
	}
}

// BenchmarkRegistry_DoAll benchmarks doing nothing across a full registry.
func BenchmarkRegistry_DoAll(b *testing.B) {
	r := donothing.NewRegistry()
	e := donothing.New()

	for i := 0; i < 20; i++ {
		name := string(rune('a' + i))
		r.MustRegister(&benchDoer{name: name, engine: e})
	}
	c := ctx()
	b.ResetTimer()
	b.ReportAllocs()

	for i := 0; i < b.N; i++ {
		_, _ = r.DoAll(c)
	}
}

type benchDoer struct {
	name   string
	engine *donothing.Engine
}

func (bd *benchDoer) Do(c context.Context) (*donothing.Result, error) {
	return &donothing.Result{}, nil
}
func (bd *benchDoer) Name() string { return bd.name }
