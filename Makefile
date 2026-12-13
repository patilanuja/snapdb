.PHONY: check build test vet fmt

check: fmt vet test build

fmt:
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

vet:
	go vet ./...

test:
	go test -race ./...

build:
	CGO_ENABLED=0 go build -o bin/snapdb ./cmd/snapdb
