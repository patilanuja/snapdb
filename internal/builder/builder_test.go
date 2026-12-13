package builder

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner/runnertest"
)

func TestArgs(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		want []string
	}{
		{
			name: "default dockerfile",
			opts: Options{ContextDir: ".", Tag: "snapdb-app:dev"},
			want: []string{"buildx", "build", "--tag=snapdb-app:dev", "--load", "."},
		},
		{
			name: "custom dockerfile",
			opts: Options{ContextDir: "app", Dockerfile: "app/Dockerfile.dev", Tag: "my:tag"},
			want: []string{"buildx", "build", "--file=app/Dockerfile.dev", "--tag=my:tag", "--load", "app"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Args(tt.opts); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Args() =\n %q\nwant\n %q", got, tt.want)
			}
		})
	}
}

func TestBuild(t *testing.T) {
	const cmd = "docker buildx build --tag=snapdb-app:dev --load ."
	errBuildx := errors.New("exit status 1: failed to solve")
	tests := []struct {
		name       string
		opts       Options
		responses  map[string]runnertest.Response
		cancel     bool
		wantErrIs  error
		wantErrMsg string
		wantCalls  []string
	}{
		{
			name:      "runs buildx with load",
			opts:      Options{ContextDir: ".", Tag: "snapdb-app:dev"},
			wantCalls: []string{cmd},
		},
		{
			name:       "buildx failure is wrapped with the tag",
			opts:       Options{ContextDir: ".", Tag: "snapdb-app:dev"},
			responses:  map[string]runnertest.Response{cmd: {Err: errBuildx}},
			wantErrIs:  errBuildx,
			wantErrMsg: "docker buildx build snapdb-app:dev",
			wantCalls:  []string{cmd},
		},
		{
			name:      "invalid options never run docker",
			opts:      Options{ContextDir: "."},
			wantErrIs: ErrInvalidOptions,
			wantCalls: []string{},
		},
		{
			name:      "cancelled context is propagated",
			opts:      Options{ContextDir: ".", Tag: "snapdb-app:dev"},
			cancel:    true,
			wantErrIs: context.Canceled,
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
			err := New(fake).Build(ctx, tt.opts)
			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Build() err = %v, want %v", err, tt.wantErrIs)
			}
			if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf("Build() err = %q, want contains %q", err, tt.wantErrMsg)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}
