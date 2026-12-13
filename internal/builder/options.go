// Package builder wraps Docker BuildKit builds with a local layer cache.
package builder

import (
	"errors"
	"fmt"
)

// ErrInvalidOptions is returned when build options are incomplete.
var ErrInvalidOptions = errors.New("invalid build options")

// Options describes a single image build.
type Options struct {
	ContextDir string // Docker build context directory.
	Tag        string // Image tag, for example snapdb-app:abc123.
	CacheDir   string // Local BuildKit cache directory.
}

// Validate reports whether all required fields are set.
func (o Options) Validate() error {
	switch {
	case o.ContextDir == "":
		return fmt.Errorf("context dir is empty: %w", ErrInvalidOptions)
	case o.Tag == "":
		return fmt.Errorf("tag is empty: %w", ErrInvalidOptions)
	case o.CacheDir == "":
		return fmt.Errorf("cache dir is empty: %w", ErrInvalidOptions)
	}
	return nil
}
