package engine

import (
	"errors"
	"testing"
)

func TestParseDB(t *testing.T) {
	tests := []struct {
		name      string
		in        string
		want      DB
		wantImage string
		wantPort  int
		wantErr   error
	}{
		{name: "postgres", in: "postgres", want: Postgres, wantImage: "postgres:16", wantPort: 5432},
		{name: "redis mixed case", in: "Redis", want: Redis, wantImage: "redis:7", wantPort: 6379},
		{name: "mysql with spaces", in: " mysql ", want: MySQL, wantImage: "mysql:8", wantPort: 3306},
		{name: "unknown", in: "mongo", wantErr: ErrUnsupportedDB},
		{name: "empty", in: "", wantErr: ErrUnsupportedDB},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := ParseDB(tt.in)
			if !errors.Is(err, tt.wantErr) {
				t.Fatalf("ParseDB(%q) err = %v, want %v", tt.in, err, tt.wantErr)
			}
			if got != tt.want {
				t.Errorf("ParseDB(%q) = %q, want %q", tt.in, got, tt.want)
			}
			if got.Image() != tt.wantImage {
				t.Errorf("Image() = %q, want %q", got.Image(), tt.wantImage)
			}
			if got.Port() != tt.wantPort {
				t.Errorf("Port() = %d, want %d", got.Port(), tt.wantPort)
			}
		})
	}
}
