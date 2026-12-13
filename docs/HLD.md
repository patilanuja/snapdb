# snapdb — High-Level Design

## Goal
One command spins up an isolated, ephemeral preview of a local app plus a temporary database
(`postgres:16`, `redis:7`, or `mysql:8`) inside a KinD cluster. Images build with Docker BuildKit
using the Docker daemon's native layer cache. A Bubble Tea + Lip Gloss TUI shows live status:

| Key   | Action                                            |
|-------|---------------------------------------------------|
| `[r]` | Wipe/reset the database (recreate DB pod, fresh data) |
| `[q]` | Destroy the preview namespace and quit            |

`SIGINT`/`SIGTERM` trigger the same teardown as `[q]`.

## Flow
```
snapdb --db postgres --dir . --port 8080
  └─ builder.Build   (docker buildx build --load, native daemon layer cache)
  └─ kube.LoadImage  (kind load docker-image)
  └─ kube.Apply      (render templates/preview.yaml.tmpl → kubectl apply -f -)
  └─ kube.WaitReady  (kubectl rollout status)
  └─ tui.Run         (status view; r → engine.ResetDB, q → engine.Teardown)
```

## Architecture
| Path | Responsibility |
|------|----------------|
| `cmd/snapdb/main.go` | Entrypoint: flag parsing, wiring dependencies, `signal.NotifyContext` for `SIGINT`/`SIGTERM`, guaranteed teardown. |
| `internal/tui` | Pure Bubble Tea state machine (`Model`, `Update`, `View`) + Lip Gloss styles. Never shells out; talks to the engine only through `tea.Cmd` / `tea.Msg`. |
| `internal/engine` | Lifecycle orchestrator: `Up(ctx)`, `ResetDB(ctx)`, `Teardown(ctx)`. Depends on `Builder` and `Kube` interfaces. |
| `internal/builder` | Docker BuildKit wrapper. `Build` runs `docker buildx build --tag=<tag> --load [--file=<dockerfile>] <context>` and relies on the daemon's native layer cache. |
| `internal/kube` | Renders embedded `text/template` manifests (`Namespace`, `Deployment`, `Service`), runs `kind load docker-image` and `kubectl` via a `CommandRunner`. |
| `templates/preview.yaml.tmpl` | Embedded (`//go:embed`) Kubernetes manifest template for app + DB. |

## Key Interfaces
```go
type CommandRunner interface {
    Run(ctx context.Context, name string, args ...string) ([]byte, error)
    RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) ([]byte, error)
}
```
All external tooling (docker, kind, kubectl) flows through `CommandRunner`, so every package is unit-testable with mocks.

## Isolation & Cleanup
- Each run gets a unique namespace `snapdb-<shortid>`; teardown = `kubectl delete namespace`.
- DB pods use `emptyDir` storage — no persistent volumes, reset = delete DB pod.
- Teardown runs on `[q]`, signals, and fatal errors (with a fresh bounded context).

## Non-Goals
Remote clusters, persistent data, multi-service apps, production deployment.
