---
name: go-senior-standards
description: Senior Go coding standards for snapdb — interfaces for os/exec, context propagation, error wrapping, CGO-free builds, table-driven tests. Use when writing or reviewing any Go code in this repo.
---

# Go Senior Standards

## Interfaces at the consumer
```go
// internal/kube (consumer defines what it needs)
type CommandRunner interface {
    Run(ctx context.Context, name string, args ...string) ([]byte, error)
    RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) ([]byte, error)
}
```
- One real implementation (`ExecRunner`, using `exec.CommandContext`), mocks in tests.
- Keep interfaces 1–3 methods. Accept interfaces, return concrete structs.

## Context
- `ctx context.Context` is the first param of every function doing I/O.
- Never store contexts in structs. Never use `context.Background()` below `main` (except teardown with a fresh timeout).

## Errors
- Wrap with `%w` and a lowercase action: `fmt.Errorf("kubectl apply: %w", err)`.
- Include stderr from failed commands in the error.
- Sentinel errors via `errors.New`, checked with `errors.Is`.

## Build
- `CGO_ENABLED=0 go build ./cmd/snapdb` must succeed.
- Embed assets with `//go:embed`; no runtime file lookups for templates.

## Tests (table-driven)
```go
tests := []struct {
    name    string
    in      Input
    want    []string
    wantErr bool
}{ /* ... */ }
for _, tt := range tests {
    t.Run(tt.name, func(t *testing.T) { /* ... */ })
}
```
- Test real logic and behavior only. Never add empty or placeholder tests (e.g. `TestPlaceholder`) to scaffold packages.
- Good targets: flag parsing, version output, template rendering, error wrapping with `errors.Is`, state transitions.
- Test docker, kind, and kubectl boundaries through `CommandRunner` with `runnertest.Fake`. Never require Docker or a live cluster in unit tests.
- Assert exact argv passed to the fake runner.
- Gate: `go vet ./... && go test -race ./...`.
