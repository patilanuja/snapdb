package builder

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"

	"github.com/patilanuja/snapdb/internal/runner/runnertest"
)

// exportRunner wraps the fake and mimics BuildKit writing a cache export on success.
type exportRunner struct {
	*runnertest.Fake
	staging string
}

func (r exportRunner) Run(ctx context.Context, name string, args ...string) ([]byte, error) {
	out, err := r.Fake.Run(ctx, name, args...)
	if err != nil {
		return out, err
	}
	if mkErr := os.MkdirAll(r.staging, 0o755); mkErr != nil {
		return nil, mkErr
	}
	return out, os.WriteFile(filepath.Join(r.staging, cacheIndex), []byte(`{"new":true}`), 0o644)
}

func writeIndex(t *testing.T, dir, body string) {
	t.Helper()
	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(dir, cacheIndex), []byte(body), 0o644); err != nil {
		t.Fatal(err)
	}
}

func TestArgs(t *testing.T) {
	tests := []struct {
		name string
		opts Options
		warm bool
		want []string
	}{
		{
			name: "cold cache omits cache-from",
			opts: Options{ContextDir: ".", Tag: "snapdb-app:dev", CacheDir: "/c/cache"},
			want: []string{"buildx", "build", "--tag=snapdb-app:dev", "--load",
				"--cache-to=type=local,dest=/c/cache.tmp,mode=max", "."},
		},
		{
			name: "warm cache adds cache-from",
			opts: Options{ContextDir: ".", Tag: "snapdb-app:dev", CacheDir: "/c/cache"},
			warm: true,
			want: []string{"buildx", "build", "--tag=snapdb-app:dev", "--load",
				"--cache-from=type=local,src=/c/cache",
				"--cache-to=type=local,dest=/c/cache.tmp,mode=max", "."},
		},
		{
			name: "custom dockerfile and builder",
			opts: Options{ContextDir: "app", Dockerfile: "app/Dockerfile.dev", Tag: "my:tag", CacheDir: "/c/cache/", Builder: "snapdb"},
			want: []string{"buildx", "build", "--builder=snapdb", "--file=app/Dockerfile.dev", "--tag=my:tag", "--load",
				"--cache-to=type=local,dest=/c/cache.tmp,mode=max", "app"},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Args(tt.opts, tt.warm); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("Args() =\n %q\nwant\n %q", got, tt.want)
			}
		})
	}
}

func TestBuild(t *testing.T) {
	errBuildx := errors.New("exit status 1: failed to solve")
	tests := []struct {
		name       string
		setup      func(t *testing.T, cache string)
		opts       func(cache string) Options
		runErr     error
		cancel     bool
		wantErrIs  error
		wantErrMsg string
		wantCalls  int
		wantFrom   bool
		wantIndex  string // expected cache index content after Build. Empty means no cache.
	}{
		{
			name:      "cold cache creates cache and omits cache-from",
			wantCalls: 1,
			wantIndex: `{"new":true}`,
		},
		{
			name:      "empty cache dir is treated as cold",
			setup:     func(t *testing.T, c string) { _ = os.MkdirAll(c, 0o755) },
			wantCalls: 1,
			wantIndex: `{"new":true}`,
		},
		{
			name:      "warm cache uses cache-from and is replaced",
			setup:     func(t *testing.T, c string) { writeIndex(t, c, `{"old":true}`) },
			wantCalls: 1,
			wantFrom:  true,
			wantIndex: `{"new":true}`,
		},
		{
			name: "stale staging dir from a crashed run is cleared",
			setup: func(t *testing.T, c string) {
				writeIndex(t, stagingDir(c), `{"stale":true}`)
			},
			wantCalls: 1,
			wantIndex: `{"new":true}`,
		},
		{
			name:       "buildx failure is wrapped and keeps old cache",
			setup:      func(t *testing.T, c string) { writeIndex(t, c, `{"old":true}`) },
			runErr:     errBuildx,
			wantErrIs:  errBuildx,
			wantErrMsg: "docker buildx build snapdb-app:dev",
			wantCalls:  1,
			wantFrom:   true,
			wantIndex:  `{"old":true}`,
		},
		{
			name:      "invalid options never run docker",
			opts:      func(c string) Options { return Options{ContextDir: ".", CacheDir: c} },
			wantErrIs: ErrInvalidOptions,
		},
		{
			name:      "cancelled context is propagated",
			cancel:    true,
			wantErrIs: context.Canceled,
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			cache := filepath.Join(t.TempDir(), "nested", "cache")
			if tt.setup != nil {
				tt.setup(t, cache)
			}
			opts := Options{ContextDir: ".", Tag: "snapdb-app:dev", CacheDir: cache}
			if tt.opts != nil {
				opts = tt.opts(cache)
			}
			fake := &runnertest.Fake{}
			if tt.runErr != nil {
				fake.Responses = map[string]runnertest.Response{
					"docker " + strings.Join(Args(opts, tt.wantFrom), " "): {Err: tt.runErr},
				}
			}
			ctx, cancel := context.WithCancel(context.Background())
			defer cancel()
			if tt.cancel {
				cancel()
			}

			err := New(exportRunner{Fake: fake, staging: stagingDir(cache)}).Build(ctx, opts)

			if !errors.Is(err, tt.wantErrIs) {
				t.Fatalf("Build() err = %v, want %v", err, tt.wantErrIs)
			}
			if tt.wantErrMsg != "" && !strings.Contains(err.Error(), tt.wantErrMsg) {
				t.Errorf("Build() err = %q, want contains %q", err, tt.wantErrMsg)
			}
			if len(fake.Calls) != tt.wantCalls {
				t.Fatalf("docker calls = %d, want %d", len(fake.Calls), tt.wantCalls)
			}
			if tt.wantCalls > 0 {
				want := "docker " + strings.Join(Args(opts, tt.wantFrom), " ")
				if got := fake.Commands()[0]; got != want {
					t.Errorf("command =\n %s\nwant\n %s", got, want)
				}
			}
			got, readErr := os.ReadFile(filepath.Join(cache, cacheIndex))
			if tt.wantIndex == "" {
				if readErr == nil {
					t.Errorf("cache index exists with %q, want none", got)
				}
			} else if string(got) != tt.wantIndex {
				t.Errorf("cache index = %q (err %v), want %q", got, readErr, tt.wantIndex)
			}
			if _, statErr := os.Stat(stagingDir(cache)); statErr == nil {
				t.Errorf("staging dir %s still exists", stagingDir(cache))
			}
		})
	}
}
