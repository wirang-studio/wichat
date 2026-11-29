GOLANGCI_VERSION := v2.1.6
GOLANGCI := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_VERSION)
AIR_VERSION := v1.62.0
AIR := go run github.com/air-verse/air@$(AIR_VERSION)

ifneq (,$(wildcard .env))
include .env
export
endif

BACKEND_ROOT := ..

.PHONY: test-cover
test-cover:
	@bash "$(BACKEND_ROOT)/scripts/coverage-gate.sh" "$(CURDIR)" 90

.PHONY: fmt lint test check dev run build docker-build

fmt:
	$(GOLANGCI) fmt ./...

lint:
	$(GOLANGCI) run ./...

test:
	go test ./...

check: fmt lint test test-cover

dev:
	$(AIR)

run:
	go run ./cmd

# Production binary (tmp/ is gitignored). Used by CI; the Docker image
# builds the same ./cmd package with its own flags.
build:
	go build -o tmp/ms-notification ./cmd

# Production image. Context is backend/ (ms-notification + wi-shared via replace).
docker-build:
	docker build -f Dockerfile -t wichat/ms-notification:dev ..
