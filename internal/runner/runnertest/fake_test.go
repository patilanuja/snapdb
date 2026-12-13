package runnertest

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner"
)

var _ runner.CommandRunner = (*Fake)(nil)

func TestFake(t *testing.T) {
	errBoom := errors.New("boom")
	tests := []struct {
		name      string
		responses map[string]Response
		cancel    bool
		stdin     string
		cmd       string
		args      []string
		wantOut   string
		wantErr   error
		wantCalls []string
		wantStdin string
	}{
		{name: "unscripted succeeds", cmd: "kind", args: []string{"get", "clusters"}, wantCalls: []string{"kind get clusters"}},
		{name: "scripted output", responses: map[string]Response{"docker version": {Out: []byte("27.0")}}, cmd: "docker", args: []string{"version"}, wantOut: "27.0", wantCalls: []string{"docker version"}},
		{name: "scripted error", responses: map[string]Response{"kubectl get ns": {Err: errBoom}}, cmd: "kubectl", args: []string{"get", "ns"}, wantErr: errBoom, wantCalls: []string{"kubectl get ns"}},
		{name: "stdin recorded", stdin: "kind: Namespace", cmd: "kubectl", args: []string{"apply", "-f", "-"}, wantCalls: []string{"kubectl apply -f -"}, wantStdin: "kind: Namespace"},
		{name: "cancelled context", cancel: true, cmd: "docker", wantErr: context.Canceled, wantCalls: []string{}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx, cancel := context.WithCancel(context.Background())
			if tt.cancel {
				cancel()
			} else {
				defer cancel()
			}
			f := &Fake{Responses: tt.responses}
			var (
				out []byte
				err error
			)
			if tt.stdin != "" {
				out, err = f.RunStdin(ctx, strings.NewReader(tt.stdin), tt.cmd, tt.args...)
			} else {
				out, err = f.Run(ctx, tt.cmd, tt.args...)
			}
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("err = %v, want %v", err, tt.wantErr)
			}
			if string(out) != tt.wantOut {
				t.Errorf("out = %q, want %q", out, tt.wantOut)
			}
			if got := f.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("Commands() = %v, want %v", got, tt.wantCalls)
			}
			if tt.wantStdin != "" && f.Calls[0].Stdin != tt.wantStdin {
				t.Errorf("stdin = %q, want %q", f.Calls[0].Stdin, tt.wantStdin)
			}
		})
	}
}
