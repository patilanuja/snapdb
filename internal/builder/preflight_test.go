package builder

import (
	"context"
	"errors"
	"fmt"
	"os/exec"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner/runnertest"
)

func TestPreflight(t *testing.T) {
	const (
		cmdInfo   = "docker info --format {{.ServerVersion}}"
		cmdBuildx = "docker buildx version"
	)
	errExit := errors.New("exit status 1")
	errMissing := fmt.Errorf("run docker: %w", exec.ErrNotFound)
	tests := []struct {
		name      string
		responses map[string]runnertest.Response
		cancel    bool
		wantErrIs []error
		wantHint  string
		wantCalls []string
	}{
		{
			name:      "docker and buildx ready",
			wantCalls: []string{cmdInfo, cmdBuildx},
		},
		{
			name:      "docker binary missing",
			responses: map[string]runnertest.Response{cmdInfo: {Err: errMissing}},
			wantErrIs: []error{ErrDockerNotInstalled, exec.ErrNotFound},
			wantHint:  "install Docker",
			wantCalls: []string{cmdInfo},
		},
		{
			name:      "daemon not running",
			responses: map[string]runnertest.Response{cmdInfo: {Err: errExit}},
			wantErrIs: []error{ErrDaemonUnreachable, errExit},
			wantHint:  "start Docker",
			wantCalls: []string{cmdInfo},
		},
		{
			name:      "buildx missing",
			responses: map[string]runnertest.Response{cmdBuildx: {Err: errExit}},
			wantErrIs: []error{ErrBuildxUnavailable, errExit},
			wantHint:  "install the buildx plugin",
			wantCalls: []string{cmdInfo, cmdBuildx},
		},
		{
			name:      "cancelled context",
			cancel:    true,
			wantErrIs: []error{context.Canceled},
			wantCalls: []string{},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}
			fake := &runnertest.Fake{Responses: tt.responses}
			err := New(fake).Preflight(ctx)
			if len(tt.wantErrIs) == 0 && err != nil {
				t.Fatalf("Preflight() err = %v, want nil", err)
			}
			for _, want := range tt.wantErrIs {
				if !errors.Is(err, want) {
					t.Errorf("Preflight() err = %v, want errors.Is %v", err, want)
				}
			}
			if tt.wantHint != "" && !strings.Contains(err.Error(), tt.wantHint) {
				t.Errorf("Preflight() err = %q, want hint %q", err, tt.wantHint)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}
