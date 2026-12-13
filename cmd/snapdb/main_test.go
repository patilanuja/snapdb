package main

import (
	"bytes"
	"strings"
	"testing"
)

func TestRun(t *testing.T) {
	tests := []struct {
		name       string
		args       []string
		wantCode   int
		wantStdout string
		wantStderr string
	}{
		{name: "no args", args: nil, wantCode: 0, wantStdout: "not implemented"},
		{name: "long version flag", args: []string{"--version"}, wantCode: 0, wantStdout: "snapdb dev"},
		{name: "short version flag", args: []string{"-v"}, wantCode: 0, wantStdout: "snapdb dev"},
		{name: "unknown arg", args: []string{"--nope"}, wantCode: 2, wantStderr: "unknown arguments"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var out, errOut bytes.Buffer
			if got := run(tt.args, &out, &errOut); got != tt.wantCode {
				t.Fatalf("run() code = %d, want %d", got, tt.wantCode)
			}
			if !strings.Contains(out.String(), tt.wantStdout) {
				t.Errorf("stdout = %q, want contains %q", out.String(), tt.wantStdout)
			}
			if !strings.Contains(errOut.String(), tt.wantStderr) {
				t.Errorf("stderr = %q, want contains %q", errOut.String(), tt.wantStderr)
			}
		})
	}
}
