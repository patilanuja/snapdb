package runner

import (
	"context"
	"errors"
	"os/exec"
	"strings"
	"testing"
	"time"
)

func TestExecRunner(t *testing.T) {
	tests := []struct {
		name       string
		stdin      string
		cmd        string
		args       []string
		timeout    time.Duration
		wantOut    string
		wantErr    bool
		wantErrIs  error
		wantErrMsg string
	}{
		{name: "stdout captured", cmd: "echo", args: []string{"hello"}, wantOut: "hello\n"},
		{name: "stdin forwarded", stdin: "from stdin", cmd: "cat", wantOut: "from stdin"},
		{name: "non zero exit includes stderr", cmd: "sh", args: []string{"-c", "echo boom >&2; exit 3"}, wantErr: true, wantErrMsg: "boom"},
		{name: "missing binary", cmd: "snapdb-no-such-binary", wantErr: true, wantErrIs: exec.ErrNotFound},
		{name: "context deadline", cmd: "sleep", args: []string{"5"}, timeout: 50 * time.Millisecond, wantErr: true, wantErrIs: context.DeadlineExceeded},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ctx := context.Background()
			if tt.timeout > 0 {
				var cancel context.CancelFunc
				ctx, cancel = context.WithTimeout(ctx, tt.timeout)
				defer cancel()
			}
			var (
				out []byte
				err error
			)
			if tt.stdin != "" {
				out, err = ExecRunner{}.RunStdin(ctx, strings.NewReader(tt.stdin), tt.cmd, tt.args...)
			} else {
				out, err = ExecRunner{}.Run(ctx, tt.cmd, tt.args...)
			}
			if (err != nil) != tt.wantErr {
				t.Fatalf("err = %v, wantErr %v", err, tt.wantErr)
			}
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Errorf("err = %v, want errors.Is %v", err, tt.wantErrIs)
			}
			if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf("err = %q, want contains %q", err, tt.wantErrMsg)
			}
			if !tt.wantErr && string(out) != tt.wantOut {
				t.Errorf("out = %q, want %q", out, tt.wantOut)
			}
		})
	}
}
