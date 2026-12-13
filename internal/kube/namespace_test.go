package kube

import (
	"errors"
	"strings"
	"testing"
)

func TestNamespaceName(t *testing.T) {
	tests := []struct {
		name    string
		id      string
		want    string
		wantErr error
	}{
		{name: "short id", id: "a1b2c3", want: "snapdb-a1b2c3"},
		{name: "with dash", id: "my-app", want: "snapdb-my-app"},
		{name: "single char", id: "x", want: "snapdb-x"},
		{name: "empty", id: "", wantErr: ErrInvalidID},
		{name: "uppercase", id: "ABC", wantErr: ErrInvalidID},
		{name: "trailing dash", id: "abc-", wantErr: ErrInvalidID},
		{name: "too long", id: strings.Repeat("a", 51), wantErr: ErrInvalidID},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := NamespaceName(tt.id)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("NamespaceName(%q) err = %v, want %v", tt.id, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("NamespaceName(%q) = %q, want %q", tt.id, got, tt.want)
			}
		})
	}
}
