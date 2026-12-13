// Package runnertest provides a scripted fake CommandRunner for unit tests.
package runnertest

import (
	"context"
	"fmt"
	"io"
	"strings"
	"sync"
)

// Call records one invocation.
type Call struct {
	Name  string
	Args  []string
	Stdin string
}

// String renders the call as a command line, for example "kubectl apply -f -".
func (c Call) String() string {
	return strings.TrimSpace(c.Name + " " + strings.Join(c.Args, " "))
}

// Response is the scripted result for a command line.
type Response struct {
	Out []byte
	Err error
}

// Fake records calls and returns scripted responses keyed by Call.String().
// Unscripted commands succeed with empty output. It is safe for concurrent use.
type Fake struct {
	mu        sync.Mutex
	Responses map[string]Response
	Calls     []Call
}

// Run implements runner.CommandRunner.
func (f *Fake) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	return f.RunStdin(ctx, nil, name, args...)
}

// RunStdin implements runner.CommandRunner.
func (f *Fake) RunStdin(ctx context.Context, stdin io.Reader, name string, args ...string) ([]byte, error) {
	if err := ctx.Err(); err != nil {
		return nil, fmt.Errorf("run %s: %w", name, err)
	}
	c := Call{Name: name, Args: append([]string(nil), args...)}
	if stdin != nil {
		b, err := io.ReadAll(stdin)
		if err != nil {
			return nil, fmt.Errorf("read stdin: %w", err)
		}
		c.Stdin = string(b)
	}
	f.mu.Lock()
	defer f.mu.Unlock()
	f.Calls = append(f.Calls, c)
	r := f.Responses[c.String()]
	return r.Out, r.Err
}

// Commands returns every recorded call as a command line.
func (f *Fake) Commands() []string {
	f.mu.Lock()
	defer f.mu.Unlock()
	out := make([]string, len(f.Calls))
	for i, c := range f.Calls {
		out[i] = c.String()
	}
	return out
}
