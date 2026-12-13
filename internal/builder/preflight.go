package builder

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
)

// Preflight errors. Callers can match them with errors.Is.
var (
	ErrDockerNotInstalled = errors.New("docker is not installed")
	ErrDaemonUnreachable  = errors.New("docker daemon is not reachable")
	ErrBuildxUnavailable  = errors.New("docker buildx is not available")
)

// Preflight checks that docker is installed, its daemon is reachable and buildx works.
// It only reads state. It never creates or changes anything.
func (b *Builder) Preflight(ctx context.Context) error {
	if _, err := b.runner.Run(ctx, "docker", "info", "--format", "{{.ServerVersion}}"); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("preflight: %w", ctxErr)
		}
		if errors.Is(err, exec.ErrNotFound) {
			return fmt.Errorf("preflight: %w (install Docker from https://docs.docker.com/get-docker/): %w", ErrDockerNotInstalled, err)
		}
		return fmt.Errorf("preflight: %w (start Docker Desktop or the docker service): %w", ErrDaemonUnreachable, err)
	}
	if _, err := b.runner.Run(ctx, "docker", "buildx", "version"); err != nil {
		if ctxErr := ctx.Err(); ctxErr != nil {
			return fmt.Errorf("preflight: %w", ctxErr)
		}
		return fmt.Errorf("preflight: %w (install the buildx plugin): %w", ErrBuildxUnavailable, err)
	}
	return nil
}
