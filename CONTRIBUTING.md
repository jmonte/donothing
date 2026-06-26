# Contributing to donothing

Thank you for your interest in contributing to `donothing` — the Go framework for
doing nothing. Before you begin, please read this guide carefully.

## Ground Rules

1. **Do not add features.** The entire purpose of this package is to do nothing.
   Any pull request that causes the package to do something will be closed.

2. **Do not remove features.** Each carefully crafted piece of nothing is load-bearing.

3. **Maintain 100% test coverage.** Every line of nothing must be tested.
   `go test -coverprofile=coverage.out ./...` must show 100%.

4. **Benchmark regressions are bugs.** Nothing must remain fast.

## Development Setup

```bash
git clone https://github.com/jmonte/donothing
cd donothing
go mod tidy
go test ./...
```

## Running the Full Check Suite

```bash
# Tests
go test -race -count=1 ./...

# Coverage
go test -coverprofile=coverage.out ./...
go tool cover -func=coverage.out

# Benchmarks
go test -bench=. -benchmem ./...

# Lint (requires golangci-lint)
golangci-lint run

# Vulnerability scan (requires govulncheck)
govulncheck ./...
```

## Submitting a Pull Request

1. Fork the repository.
2. Create a branch: `git checkout -b fix/typo-in-nothing`
3. Make your changes (remember: they must still do nothing).
4. Ensure all checks pass (see above).
5. Open a PR against `main`.

All PRs require at least one approval and green CI before merging.

## Code Style

- Run `gofmt -w .` before committing.
- Follow standard Go naming conventions.
- Do not add comments that explain *what* the code does — well-named
  identifiers already do that. Only add comments for non-obvious *why*.

## Reporting Issues

Open a GitHub issue. Please include:

- Go version (`go version`)
- OS and architecture
- A minimal reproducer demonstrating that something happened when it should not have
