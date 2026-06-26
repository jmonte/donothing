# CLAUDE.md — donothing

This file contains guidance for AI assistants (Claude Code or similar) working
on the `donothing` codebase. Read this before making any changes.

---

## What this project is

`donothing` is a Go library that does absolutely nothing. This is intentional.
Any change that causes the package to do something is a defect.

---

## Repository layout

```
donothing/
├── doc.go              # Package-level godoc
├── donothing.go        # Engine, Builder, Processor, Payload, Result, Do()
├── errors.go           # Sentinel errors + NothingError
├── middleware.go       # Middleware type, HandlerFunc, Chain, built-in middleware
├── options.go          # Functional options, RetryOptions, Hooks
├── registry.go         # Registry, Doer interface
├── donothing_test.go   # Unit tests (external package: donothing_test)
├── benchmark_test.go   # Benchmarks
├── wiki/               # Local copy of GitHub wiki pages
└── .github/            # CI workflows, issue templates, PR template, CODEOWNERS
```

---

## Development commands

```bash
make test        # go test -v -race -count=1 ./...
make coverage    # coverage report — must stay at 100%
make lint        # golangci-lint run
make benchmark   # go test -bench=. -benchmem -benchtime=3s ./...
make vet         # go vet ./...
make tidy        # go mod tidy && go mod verify
make help        # list all targets
```

---

## Invariants — never break these

1. **100% test coverage.** Run `make coverage` before every commit. If a line
   is not covered, add a test.

2. **No external dependencies.** `go.mod` must stay dependency-free. The whole
   point is that nothing has no baggage.

3. **Race-detector clean.** All tests run with `-race`. Do not introduce
   shared state that is not protected by an atomic or mutex.

4. **All exported identifiers have godoc.** This is a public library.

5. **License header on every `.go` file.** The header is:
   ```go
   // Copyright (c) 2024 jmonte. All rights reserved.
   // Use of this source code is governed by the MIT License
   // found in the LICENSE file.
   ```

---

## Code style

- Follow standard Go conventions (`gofmt`, `goimports`).
- Tests live in `package donothing_test` (external test package) to enforce
  API-only access — no white-box testing of unexported internals.
- No comments that explain *what* code does. Only add comments for non-obvious
  *why* (hidden constraints, workarounds, subtle invariants).
- Benchmarks go in `benchmark_test.go`. Use `b.ReportAllocs()`.

---

## Adding new middleware

1. Add the constructor to `middleware.go` following the existing pattern.
2. Add a `TestMiddleware_<Name>_DoesNotError` test in `donothing_test.go`.
3. Add a usage example in `wiki/Middleware.md`.
4. Verify coverage is still 100%.

---

## Adding new options

1. Add the option function to `options.go`.
2. Add the corresponding builder method to the `Builder` in `donothing.go`.
3. Consume the option in `engineConfig` and the relevant execution path.
4. Add tests for both the `New(WithX(...))` and `NewBuilder().WithX(...).Build()` forms.

---

## Cutting a release

1. Ensure CI is green on `main`.
2. Update `CHANGELOG.md` — move the `[Unreleased]` section to the new version.
3. Create and push a semver tag: `git tag v1.x.y && git push origin v1.x.y`
4. The `release.yml` workflow handles the rest (GitHub Release, pkg.go.dev ping).

---

## What NOT to do

- Do not add functionality. This package does nothing.
- Do not add external dependencies. Nothing needs no runtime deps.
- Do not skip the race detector (`-race`) in tests.
- Do not reduce test coverage below 100%.
- Do not use `//nolint` directives without a comment explaining why.
- Do not merge a PR that has failing CI.
