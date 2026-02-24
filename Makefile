# kite-plugin-sdk — Go library Makefile
# Targets: test, lint, fmt, mod, tidy, coverage, clean, install-pre-commit

GO   := go
ROOT := .

# -----------------------------------------------------------------------------
# Test
# -----------------------------------------------------------------------------
.PHONY: test
test:
	$(GO) test ./...

.PHONY: test-race
test-race:
	$(GO) test -race ./...

.PHONY: test-short
test-short:
	$(GO) test -short ./...

# Coverage: run tests with coverage, then open HTML report (optional)
.PHONY: coverage
coverage:
	$(GO) test -coverprofile=coverage.out ./...
	$(GO) tool cover -html=coverage.out -o coverage.html
	@echo "Coverage report: coverage.html"

# -----------------------------------------------------------------------------
# Lint and format
# -----------------------------------------------------------------------------
.PHONY: lint
lint:
	$(GO) vet ./...
	@command -v golangci-lint >/dev/null 2>&1 && golangci-lint run ./... || true

.PHONY: fmt
fmt:
	$(GO) fmt ./...
	@command -v gofumpt >/dev/null 2>&1 && gofumpt -w . || true

.PHONY: fmt-check
fmt-check:
	@command -v gofumpt >/dev/null 2>&1 && gofumpt -l . || true

# -----------------------------------------------------------------------------
# Dependencies
# -----------------------------------------------------------------------------
.PHONY: mod
mod:
	$(GO) mod download
	$(GO) mod verify

.PHONY: tidy
tidy:
	$(GO) mod tidy

# -----------------------------------------------------------------------------
# Install (library: install nothing by default; optional install of tools)
# -----------------------------------------------------------------------------
.PHONY: install-pre-commit
install-pre-commit:
	pre-commit install

# -----------------------------------------------------------------------------
# Clean
# -----------------------------------------------------------------------------
.PHONY: clean
clean:
	rm -f coverage.out coverage.html
