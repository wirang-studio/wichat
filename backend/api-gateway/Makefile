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

.PHONY: test-auth-cover
test-auth-cover:
	@COVERAGE_SCOPE_FILE=coverage.scope.auth COVERAGE_MIN_FILE=.coverage-min.auth bash "$(BACKEND_ROOT)/scripts/coverage-gate.sh" "$(CURDIR)" 80

.PHONY: fmt lint test check dev run build docker-build tunnel

fmt:
	$(GOLANGCI) fmt ./...

lint:
	$(GOLANGCI) run ./...

test:
	go test ./...

check: fmt lint test test-cover test-auth-cover

dev:
	$(AIR)

run:
	go run ./cmd

# Production binary (tmp/ is gitignored). Used by CI; the Docker image
# builds the same ./cmd package with its own flags.
build:
	go build -o tmp/api-gateway ./cmd

# Production image. Context is backend/ (api-gateway + wi-shared + ms-user
# via the replace directives in go.mod).
docker-build:
	docker build -f Dockerfile -t wichat/api-gateway:dev ..

TUNNEL_ORIGIN ?= https://wichat.wistudio.my.id
TUNNEL_TRUSTED_PROXIES ?= 127.0.0.1,::1

tunnel:
	WEB_ORIGIN=$(TUNNEL_ORIGIN) TRUSTED_PROXIES=$(TUNNEL_TRUSTED_PROXIES) go run ./cmd
