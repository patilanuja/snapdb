package kube

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner/runnertest"
)

func TestLoadImage(t *testing.T) {
	const (
		getClusters = "kind get clusters"
		image       = "snapdb-app:abc123"
	)
	loadCmd := func(cluster string) string {
		return "kind load docker-image " + image + " --name " + cluster
	}
	errExit := errors.New("exit status 1")
	tests := []struct {
		name       string
		cluster    string
		image      string
		responses  map[string]runnertest.Response
		cancel     bool
		wantErrIs  error
		wantErrMsg string
		wantCalls  []string
	}{
		{
			name:      "default cluster",
			cluster:   DefaultCluster,
			image:     image,
			responses: map[string]runnertest.Response{getClusters: {Out: []byte("kind\n")}},
			wantCalls: []string{getClusters, loadCmd("kind")},
		},
		{
			name:      "custom cluster among several",
			cluster:   "snapdb-dev",
			image:     image,
			responses: map[string]runnertest.Response{getClusters: {Out: []byte("kind\nsnapdb-dev\nother\n")}},
			wantCalls: []string{getClusters, loadCmd("snapdb-dev")},
		},
		{
			name:       "cluster missing gives create hint",
			cluster:    "snapdb-dev",
			image:      image,
			responses:  map[string]runnertest.Response{getClusters: {Out: []byte("kind\n")}},
			wantErrIs:  ErrClusterNotFound,
			wantErrMsg: "kind create cluster --name snapdb-dev",
			wantCalls:  []string{getClusters},
		},
		{
			name:      "no clusters at all",
			cluster:   DefaultCluster,
			image:     image,
			wantErrIs: ErrClusterNotFound,
			wantCalls: []string{getClusters},
		},
		{
			name:      "cluster name is not a prefix match",
			cluster:   "snap",
			image:     image,
			responses: map[string]runnertest.Response{getClusters: {Out: []byte("snapdb\n")}},
			wantErrIs: ErrClusterNotFound,
			wantCalls: []string{getClusters},
		},
		{
			name:       "get clusters failure is wrapped",
			cluster:    DefaultCluster,
			image:      image,
			responses:  map[string]runnertest.Response{getClusters: {Err: errExit}},
			wantErrIs:  errExit,
			wantErrMsg: "list kind clusters",
			wantCalls:  []string{getClusters},
		},
		{
			name:    "load failure names image and cluster",
			cluster: DefaultCluster,
			image:   image,
			responses: map[string]runnertest.Response{
				getClusters:     {Out: []byte("kind\n")},
				loadCmd("kind"): {Err: errExit},
			},
			wantErrIs:  errExit,
			wantErrMsg: "load image snapdb-app:abc123 into kind cluster kind",
			wantCalls:  []string{getClusters, loadCmd("kind")},
		},
		{name: "empty cluster", cluster: "", image: image, wantErrIs: ErrInvalidCluster, wantCalls: []string{}},
		{name: "uppercase cluster", cluster: "Kind", image: image, wantErrIs: ErrInvalidCluster, wantCalls: []string{}},
		{name: "empty image", cluster: DefaultCluster, image: "", wantErrIs: ErrInvalidImage, wantCalls: []string{}},
		{name: "flag-like image", cluster: DefaultCluster, image: "--help", wantErrIs: ErrInvalidImage, wantCalls: []string{}},
		{name: "image with space", cluster: DefaultCluster, image: "a b", wantErrIs: ErrInvalidImage, wantCalls: []string{}},
		{
			name:      "cancelled context runs nothing",
			cluster:   DefaultCluster,
			image:     image,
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
			err := New(fake).LoadImage(ctx, tt.cluster, tt.image)
			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("LoadImage() err = %v, want %v", err, tt.wantErrIs)
			}
			if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf("err = %q, want contains %q", err, tt.wantErrMsg)
			}
			if got := fake.Commands(); !reflect.DeepEqual(got, tt.wantCalls) {
				t.Errorf("commands = %q, want %q", got, tt.wantCalls)
			}
		})
	}
}
