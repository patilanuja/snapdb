package kube

import (
	"bufio"
	"bytes"
	"context"
	"errors"
	"fmt"
	"regexp"
	"strings"
)

// DefaultCluster is the kind cluster name kind itself uses by default.
const DefaultCluster = "kind"

// Errors returned by the kind helpers. Callers can match them with errors.Is.
var (
	ErrInvalidCluster  = errors.New("invalid kind cluster name")
	ErrInvalidImage    = errors.New("invalid image reference")
	ErrClusterNotFound = errors.New("kind cluster not found")
)

// Runner runs an external command and returns its stdout.
// runner.ExecRunner and runnertest.Fake both satisfy it.
type Runner interface {
	Run(ctx context.Context, name string, args ...string) ([]byte, error)
}

// Client drives kind and kubectl through a Runner.
type Client struct {
	runner Runner
}

// New returns a Client that runs commands through r.
func New(r Runner) *Client {
	return &Client{runner: r}
}

var clusterName = regexp.MustCompile(`^[a-z0-9]([a-z0-9.-]{0,48}[a-z0-9])?$`)

// LoadImage checks that the kind cluster exists and loads image into its nodes.
// It does not create clusters.
func (c *Client) LoadImage(ctx context.Context, cluster, image string) error {
	if err := validateLoad(cluster, image); err != nil {
		return fmt.Errorf("load image %q into kind cluster %q: %w", image, cluster, err)
	}
	if err := c.ensureCluster(ctx, cluster); err != nil {
		return fmt.Errorf("load image %s into kind cluster %s: %w", image, cluster, err)
	}
	if _, err := c.runner.Run(ctx, "kind", "load", "docker-image", image, "--name", cluster); err != nil {
		return fmt.Errorf("load image %s into kind cluster %s: %w", image, cluster, err)
	}
	return nil
}

func (c *Client) ensureCluster(ctx context.Context, cluster string) error {
	out, err := c.runner.Run(ctx, "kind", "get", "clusters")
	if err != nil {
		return fmt.Errorf("list kind clusters: %w", err)
	}
	sc := bufio.NewScanner(bytes.NewReader(out))
	for sc.Scan() {
		if strings.TrimSpace(sc.Text()) == cluster {
			return nil
		}
	}
	return fmt.Errorf("%w (create it with `kind create cluster --name %s`)", ErrClusterNotFound, cluster)
}

func validateLoad(cluster, image string) error {
	if !clusterName.MatchString(cluster) {
		return ErrInvalidCluster
	}
	// A leading dash would be parsed by kind as a flag.
	if image == "" || strings.HasPrefix(image, "-") || strings.ContainsAny(image, " \t\r\n") {
		return ErrInvalidImage
	}
	return nil
}
