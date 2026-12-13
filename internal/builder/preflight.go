package builder

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// DefaultBuilderName is the buildx builder instance snapdb creates and reuses.
const DefaultBuilderName = "snapdb"

// driverContainer is the only buildx driver that supports local cache export.
const driverContainer = "docker-container"

// Preflight errors. Callers can match them with errors.Is.
var (
	ErrDockerUnavailable = errors.New("docker is not available")
	ErrBuildxUnavailable = errors.New("docker buildx is not available")
	ErrWrongDriver       = errors.New("buildx builder uses the wrong driver")
)

var driverLine = regexp.MustCompile(`(?m)^Driver:\s+(\S+)`)

// Preflight checks that the Docker daemon and the buildx plugin are usable.
func (b *Builder) Preflight(ctx context.Context) error {
	if _, err := b.runner.Run(ctx, "docker", "version", "--format", "{{.Server.Version}}"); err != nil {
		return fmt.Errorf("preflight: %w (install Docker and start the daemon): %w", ErrDockerUnavailable, err)
	}
	if _, err := b.runner.Run(ctx, "docker", "buildx", "version"); err != nil {
		return fmt.Errorf("preflight: %w (install the buildx plugin): %w", ErrBuildxUnavailable, err)
	}
	return nil
}

// EnsureBuilder makes sure a docker-container buildx builder called name exists.
// It reuses an existing builder and creates one only when it is missing.
// It never removes or changes a builder that uses another driver.
func (b *Builder) EnsureBuilder(ctx context.Context, name string) error {
	out, err := b.runner.Run(ctx, "docker", "buildx", "inspect", name)
	if err == nil {
		return checkDriver(name, string(out))
	}
	if ctxErr := ctx.Err(); ctxErr != nil {
		return fmt.Errorf("inspect buildx builder %s: %w", name, ctxErr)
	}
	if !isNotFound(err) {
		return fmt.Errorf("inspect buildx builder %s: %w", name, err)
	}
	_, err = b.runner.Run(ctx, "docker", "buildx", "create", "--name", name, "--driver", driverContainer)
	if err != nil && !isAlreadyExists(err) {
		return fmt.Errorf("create buildx builder %s: %w", name, err)
	}
	return nil
}

// Prepare runs Preflight and then EnsureBuilder.
func (b *Builder) Prepare(ctx context.Context, name string) error {
	if err := b.Preflight(ctx); err != nil {
		return err
	}
	return b.EnsureBuilder(ctx, name)
}

func checkDriver(name, inspectOut string) error {
	m := driverLine.FindStringSubmatch(inspectOut)
	if m == nil {
		return fmt.Errorf("inspect buildx builder %s: driver not found in output", name)
	}
	if m[1] != driverContainer {
		return fmt.Errorf("buildx builder %s has driver %q, want %q (remove it with `docker buildx rm %s`): %w",
			name, m[1], driverContainer, name, ErrWrongDriver)
	}
	return nil
}

// isNotFound matches the buildx error for a missing builder, for example: no builder "snapdb" found.
func isNotFound(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "no builder") && strings.Contains(msg, "found")
}

// isAlreadyExists matches a create race where another process made the builder first.
func isAlreadyExists(err error) bool {
	return strings.Contains(err.Error(), "existing instance")
}
