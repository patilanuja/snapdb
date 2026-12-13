---
name: release-engineering
description: Release flow for snapdb — release-please on main, prod→main promotion, CGO-free cross-compiled binaries. Use when touching CI, versioning, or releases.
---

# Release Engineering

## Flow
1. Feature PRs merge into `prod`.
2. Promote `prod` → `main` (fast-forward / promotion PR).
3. `release-please` (GitHub Action on `main`) opens a Release PR from Conventional Commits, bumping version + `CHANGELOG.md`.
4. Merging the Release PR tags `vX.Y.Z` and triggers the build job.
5. Sync back: `main` → `prod` so release commits exist on both.

## Build
- `CGO_ENABLED=0 GOOS={linux,darwin} GOARCH={amd64,arm64} go build -trimpath -ldflags "-s -w -X main.version=$VERSION" ./cmd/snapdb`.
- Attach binaries + `checksums.txt` to the GitHub Release (GoReleaser acceptable).

## CI (on PRs to prod)
- `gofmt` check, `go vet ./...`, `go test -race ./...`, `golangci-lint run`.
- CI changes go on `ci/*` branches with `ci:` commits.

## Rules
- Never hand-edit versions or tags; release-please owns them.
- Never push directly to `main`.
