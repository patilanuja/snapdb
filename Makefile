GOLANGCI_LINT ?= golangci-lint

.PHONY: check build test vet fmt lint

check: fmt vet lint test build

fmt:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

vet:
	go vet ./...

lint:
	$(GOLANGCI_LINT) run ./...

test:
	go test -race ./...

build:
	CGO_ENABLED=0 go build -o bin/snapdb ./cmd/snapdb
