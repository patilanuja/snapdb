package builder

import (
	"context"
	"fmt"
)

// Runner runs an external command and returns its stdout.
// runner.ExecRunner and runnertest.Fake both satisfy it.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// Builder builds images with docker buildx.
type Builder struct {
	runner Runner
}

// New returns a Builder that runs commands through r.
func New(r Runner) *Builder {
	return &Builder{runner: r}
}

// Build runs docker buildx build for opts and loads the image into the local daemon,
// so kind can sideload it. Repeat builds reuse the daemon's native layer cache.
func (b *Builder) Build(ctx context.Context, opts Options) error {
	if err := opts.Validate(); err != nil {
		return fmt.Errorf("build %s: %w", opts.Tag, err)
	}
	if _, err := b.runner.Run(ctx, "docker", Args(opts)...); err != nil {
		return fmt.Errorf("docker buildx build %s: %w", opts.Tag, err)
	}
	return nil
}

// Args returns the docker CLI arguments for a build.
func Args(opts Options) []string {
	args := []string{"buildx", "build"}
	if opts.Dockerfile != "" {
		args = append(args, "--file="+opts.Dockerfile)
	}
	return append(args, "--tag="+opts.Tag, "--load", opts.ContextDir)
}
