// Package kube renders preview manifests and drives kind and kubectl.
package kube

import (
	"errors"
	"fmt"
	"regexp"
)

// NamespacePrefix prefixes every preview namespace.
const NamespacePrefix = "snapdb-"

// ErrInvalidID is returned when a preview ID is not a valid DNS label part.
var ErrInvalidID = errors.New("invalid preview id")

var idPattern = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,48}[a-z0-9])?$`)

// NamespaceName returns the namespace for a preview ID.
func NamespaceName(id string) (string, error) {
	if !idPattern.MatchString(id) {
		return "", fmt.Errorf("namespace for %q: %w", id, ErrInvalidID)
	}
	return NamespacePrefix + id, nil
}
