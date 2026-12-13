package builder

import (
	"errors"
	"testing"
)

func TestOptionsValidate(t *testing.T) {
	valid := Options{ContextDir: ".", Tag: "snapdb-app:dev", CacheDir: ".snapdb-cache"}
	tests := []struct {
		name    string
		mutate  func(*Options)
		wantErr error
	}{
		{name: "valid", mutate: func(*Options) {}},
		{name: "missing context", mutate: func(o *Options) { o.ContextDir = "" }, wantErr: ErrInvalidOptions},
		{name: "missing tag", mutate: func(o *Options) { o.Tag = "" }, wantErr: ErrInvalidOptions},
		{name: "missing cache", mutate: func(o *Options) { o.CacheDir = "" }, wantErr: ErrInvalidOptions},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			o := valid
			tt.mutate(&o)
			if err := o.Validate(); !errors.Is(err, tt.wantErr) {
				t.Fatalf("Validate() = %v, want %v", err, tt.wantErr)
			}
		})
	}
}
