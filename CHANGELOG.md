# Changelog

All notable changes to `donothing` are documented in this file.

The format follows [Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

---

## [Unreleased]

### Added
- Nothing planned.

### Changed
- Nothing will change.

### Removed
- Nothing will be removed.

---

## [1.0.0] — 2024-12-01

### Added
- Initial release of `donothing`.
- `Engine` with functional options pattern (`WithConcurrency`, `WithTimeout`, `WithRetry`, `WithMiddleware`, `WithHooks`, `WithVerbose`).
- `Builder` fluent API for constructing `Engine` instances.
- `Processor` for fan-out nothing across a worker pool.
- `Registry` for named `Doer` management with thread-safe `Register`, `Lookup`, `Unregister`, `DoAll`.
- `Doer` interface for extending the nothing ecosystem.
- Built-in middleware: `LoggingMiddleware`, `MetricsMiddleware`, `TracingMiddleware`, `RecoveryMiddleware`, `TimeoutMiddleware`, `RateLimitMiddleware`, `AuthMiddleware`.
- `Chain` for composing multiple middleware.
- Lifecycle hooks: `BeforeNothing`, `AfterNothing`, `OnRetry`.
- Exponential-backoff retry with configurable `MaxAttempts`, `InitialDelay`, `MaxDelay`, `Multiplier`.
- Package-level `Do(ctx)` convenience function via `DefaultEngine`.
- Six sentinel errors plus structured `NothingError`.
- 100% test coverage with race detector enabled.
- Benchmark suite (`BenchmarkDo`, `BenchmarkExecute`, `BenchmarkDo_WithFullMiddlewareStack`, `BenchmarkDo_Parallel`, `BenchmarkProcessor_ProcessAll`, `BenchmarkRegistry_DoAll`).
- GitHub Actions workflows: CI (lint, build matrix, test, coverage, benchmarks, security), Release, Dependency Review, Stale issue management.
- GoReleaser configuration.
- Renovate dependency update configuration.
- Full wiki documentation.

[Unreleased]: https://github.com/jmonte/donothing/compare/v1.0.0...HEAD
[1.0.0]: https://github.com/jmonte/donothing/releases/tag/v1.0.0
