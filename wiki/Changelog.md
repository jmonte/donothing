# Changelog (Wiki)

This page mirrors the [CHANGELOG.md](https://github.com/jmonte/donothing/blob/main/CHANGELOG.md)
at the repository root. Refer to that file for the authoritative change log.

---

## v1.0.0 — 2024-12-01

Initial release. The definitive Go framework for doing nothing.

**Highlights:**
- `Engine` with functional options, builder API, retry, hooks, and middleware
- `Registry` for named `Doer` management
- `Processor` for concurrent batch nothing
- 7 built-in middleware (logging, metrics, tracing, recovery, timeout, rate-limit, auth)
- `Chain` for middleware composition
- 100% test coverage with race detector
- Full CI pipeline (lint, cross-platform build, test, coverage, benchmarks, security)
- GoReleaser, Renovate, Stale bot configured

---

For detailed entries, see [CHANGELOG.md](https://github.com/jmonte/donothing/blob/main/CHANGELOG.md).
