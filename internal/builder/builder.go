package builder

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
)

// Runner runs an external command and returns its stdout.
// runner.ExecRunner and runnertest.Fake both satisfy it.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// cacheIndex is the file BuildKit writes at the root of a local cache export.
const cacheIndex = "index.json"

// Builder builds images with docker buildx and a local layer cache.
type Builder struct {
	runner Runner
}

// New returns a Builder that runs commands through r.
func New(r Runner) *Builder {
	return &Builder{runner: r}
}

// Build runs docker buildx build for opts and loads the image into the local daemon.
//
// The cache is exported to a sibling staging directory and swapped in only after a
// successful build. This keeps the cache from growing without bound and leaves the
// previous cache intact when a build fails.
func (b *Builder) Build(ctx context.Context, opts Options) error {
	if err := opts.Validate(); err != nil {
		return fmt.Errorf("build %s: %w", opts.Tag, err)
	}
	staging := stagingDir(opts.CacheDir)
	if err := os.MkdirAll(filepath.Dir(opts.CacheDir), 0o755); err != nil {
		return fmt.Errorf("create cache parent dir: %w", err)
	}
	if err := os.RemoveAll(staging); err != nil {
		return fmt.Errorf("clear stale cache staging dir: %w", err)
	}
	warm, err := cacheExists(opts.CacheDir)
	if err != nil {
		return fmt.Errorf("inspect cache dir: %w", err)
	}
	if _, err := b.runner.Run(ctx, "docker", Args(opts, warm)...); err != nil {
		_ = os.RemoveAll(staging)
		return fmt.Errorf("docker buildx build %s: %w", opts.Tag, err)
	}
	if err := swapCache(opts.CacheDir, staging); err != nil {
		return fmt.Errorf("update build cache: %w", err)
	}
	return nil
}

// Args returns the docker CLI arguments for a build.
// warmCache adds --cache-from. It must be false when no cache has been exported yet.
func Args(opts Options, warmCache bool) []string {
	args := []string{"buildx", "build"}
	if opts.Builder != "" {
		args = append(args, "--builder="+opts.Builder)
	}
	if opts.Dockerfile != "" {
		args = append(args, "--file="+opts.Dockerfile)
	}
	args = append(args, "--tag="+opts.Tag, "--load")
	if warmCache {
		args = append(args, "--cache-from=type=local,src="+opts.CacheDir)
	}
	args = append(args,
		"--cache-to=type=local,dest="+stagingDir(opts.CacheDir)+",mode=max",
		opts.ContextDir,
	)
	return args
}

func stagingDir(cacheDir string) string {
	return filepath.Clean(cacheDir) + ".tmp"
}

// cacheExists reports whether dir holds a previous BuildKit cache export.
func cacheExists(dir string) (bool, error) {
	_, err := os.Stat(filepath.Join(dir, cacheIndex))
	switch {
	case err == nil:
		return true, nil
	case errors.Is(err, fs.ErrNotExist):
		return false, nil
	default:
		return false, err
	}
}

// swapCache replaces cacheDir with staging when the build exported a cache.
func swapCache(cacheDir, staging string) error {
	ok, err := cacheExists(staging)
	if err != nil {
		return err
	}
	if !ok {
		return nil
	}
	if err := os.RemoveAll(cacheDir); err != nil {
		return err
	}
	return os.Rename(staging, cacheDir)
}
