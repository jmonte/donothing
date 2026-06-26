.PHONY: all build test lint coverage benchmark vet tidy clean help

GOBIN ?= $(shell go env GOPATH)/bin
COVERAGE_OUT := coverage.out
COVERAGE_HTML := coverage.html
BENCH_OUT := benchmark-results.txt

## all: run vet, lint, and tests (default target)
all: vet lint test

## build: compile the package
build:
	@echo "==> Building..."
	go build ./...

## test: run all unit tests with race detector
test:
	@echo "==> Running tests..."
	go test -v -race -count=1 ./...

## coverage: run tests and generate coverage report
coverage:
	@echo "==> Generating coverage report..."
	go test -race -coverprofile=$(COVERAGE_OUT) -covermode=atomic ./...
	go tool cover -func=$(COVERAGE_OUT)
	go tool cover -html=$(COVERAGE_OUT) -o $(COVERAGE_HTML)
	@echo "==> HTML report: $(COVERAGE_HTML)"

## benchmark: run all benchmarks
benchmark:
	@echo "==> Running benchmarks..."
	go test -bench=. -benchmem -benchtime=3s ./... | tee $(BENCH_OUT)

## lint: run golangci-lint
lint:
	@echo "==> Linting..."
	@which golangci-lint > /dev/null || (echo "golangci-lint not found — run: go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest" && exit 1)
	golangci-lint run ./...

## vet: run go vet
vet:
	@echo "==> Vetting..."
	go vet ./...

## tidy: tidy and verify go modules
tidy:
	@echo "==> Tidying modules..."
	go mod tidy
	go mod verify

## vuln: check for known vulnerabilities
vuln:
	@echo "==> Checking vulnerabilities..."
	@which govulncheck > /dev/null || go install golang.org/x/vuln/cmd/govulncheck@latest
	govulncheck ./...

## clean: remove generated artefacts
clean:
	@echo "==> Cleaning..."
	@rm -f $(COVERAGE_OUT) $(COVERAGE_HTML) $(BENCH_OUT)
	@rm -rf dist/

## help: print this help message
help:
	@echo "Usage: make <target>"
	@echo ""
	@grep -E '^## ' $(MAKEFILE_LIST) | sed 's/## /  /' | column -t -s ':'
