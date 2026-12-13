package builder

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner/runnertest"
)

const (
	cmdDockerVersion = "docker version --format {{.Server.Version}}"
	cmdBuildxVersion = "docker buildx version"
	cmdInspect       = "docker buildx inspect snapdb"
	cmdCreate        = "docker buildx create --name snapdb --driver docker-container"
)

func inspectOut(driver string) []byte {
	return []byte("Name:          snapdb\nDriver:        " + driver + "\nLast Activity: 2026-12-13\n")
}

var errNotFound = errors.New(`run docker: exit status 1: ERROR: no builder "snapdb" found`)

func TestPreflight(t *testing.T) {
	errExit := errors.New("exit status 1")
	tests := []struct {
		name      string
		responses map[string]runnertest.Response
		cancel    bool
		wantErrIs error
		wantCalls []string
	}{
		{
			name:      "docker and buildx available",
			wantCalls: []string{cmdDockerVersion, cmdBuildxVersion},
		},
		{
			name:      "docker daemon down",
			responses: map[string]runnertest.Response{cmdDockerVersion: {Err: errExit}},
			wantErrIs: ErrDockerUnavailable,
			wantCalls: []string{cmdDockerVersion},
		},
		{
			name:      "buildx plugin missing",
			responses: map[string]runnertest.Response{cmdBuildxVersion: {Err: errExit}},
			wantErrIs: ErrBuildxUnavailable,
			wantCalls: []string{cmdDockerVersion, cmdBuildxVersion},
		},
		{
			name:      "cancelled context",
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
			err := New(fake).Preflight(ctx)
			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Preflight() err = %v, want %v", err, tt.wantErrIs)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}

func TestEnsureBuilder(t *testing.T) {
	errDaemon := errors.New("run docker: exit status 1: Cannot connect to the Docker daemon")
	errCreate := errors.New("run docker: exit status 1: permission denied")
	errExists := errors.New(`run docker: exit status 1: ERROR: existing instance for "snapdb" but no append mode`)
	tests := []struct {
		name       string
		responses  map[string]runnertest.Response
		cancel     bool
		wantErrIs  error
		wantErrMsg string
		wantCalls  []string
	}{
		{
			name:      "existing docker-container builder is reused",
			responses: map[string]runnertest.Response{cmdInspect: {Out: inspectOut("docker-container")}},
			wantCalls: []string{cmdInspect},
		},
		{
			name:      "missing builder is created",
			responses: map[string]runnertest.Response{cmdInspect: {Err: errNotFound}},
			wantCalls: []string{cmdInspect, cmdCreate},
		},
		{
			name: "create race with another process is ok",
			responses: map[string]runnertest.Response{
				cmdInspect: {Err: errNotFound},
				cmdCreate:  {Err: errExists},
			},
			wantCalls: []string{cmdInspect, cmdCreate},
		},
		{
			name:       "existing builder with docker driver is rejected and left alone",
			responses:  map[string]runnertest.Response{cmdInspect: {Out: inspectOut("docker")}},
			wantErrIs:  ErrWrongDriver,
			wantErrMsg: "docker buildx rm snapdb",
			wantCalls:  []string{cmdInspect},
		},
		{
			name:       "inspect output without driver",
			responses:  map[string]runnertest.Response{cmdInspect: {Out: []byte("Name: snapdb\n")}},
			wantErrMsg: "driver not found",
			wantCalls:  []string{cmdInspect},
		},
		{
			name:       "inspect failure other than not found is not masked",
			responses:  map[string]runnertest.Response{cmdInspect: {Err: errDaemon}},
			wantErrIs:  errDaemon,
			wantErrMsg: "inspect buildx builder snapdb",
			wantCalls:  []string{cmdInspect},
		},
		{
			name: "create failure is wrapped",
			responses: map[string]runnertest.Response{
				cmdInspect: {Err: errNotFound},
				cmdCreate:  {Err: errCreate},
			},
			wantErrIs:  errCreate,
			wantErrMsg: "create buildx builder snapdb",
			wantCalls:  []string{cmdInspect, cmdCreate},
		},
		{
			name:      "cancelled context never creates a builder",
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
			err := New(fake).EnsureBuilder(ctx, DefaultBuilderName)
			if tt.wantErrIs != nil && !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("EnsureBuilder() err = %v, want %v", err, tt.wantErrIs)
			}
			if tt.wantErrIs == nil && tt.wantErrMsg == "" && err != nil {
				t.Fatalf("EnsureBuilder() err = %v, want nil", err)
			}
			if tt.wantErrMsg != "" && (err == nil || !strings.Contains(err.Error(), tt.wantErrMsg)) {
				t.Errorf("EnsureBuilder() err = %v, want contains %q", err, tt.wantErrMsg)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}

func TestPrepare(t *testing.T) {
	tests := []struct {
		name      string
		responses map[string]runnertest.Response
		wantErrIs error
		wantCalls []string
	}{
		{
			name:      "runs preflight then creates builder",
			responses: map[string]runnertest.Response{cmdInspect: {Err: errNotFound}},
			wantCalls: []string{cmdDockerVersion, cmdBuildxVersion, cmdInspect, cmdCreate},
		},
		{
			name:      "stops before builder setup when docker is down",
			responses: map[string]runnertest.Response{cmdDockerVersion: {Err: errors.New("exit status 1")}},
			wantErrIs: ErrDockerUnavailable,
			wantCalls: []string{cmdDockerVersion},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			fake := &runnertest.Fake{Responses: tt.responses}
			err := New(fake).Prepare(context.Background(), DefaultBuilderName)
			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Prepare() err = %v, want %v", err, tt.wantErrIs)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}
