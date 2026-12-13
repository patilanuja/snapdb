package kube

import (
	"errors"
	"flag"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
)

var update = flag.Bool("update", false, "rewrite golden files")

func baseData() ManifestData {
	return ManifestData{
		Namespace: "snapdb-abc123",
		App:       AppSpec{Image: "snapdb-app:abc123", Port: 8080},
	}
}

func TestRenderPreviewGolden(t *testing.T) {
	tests := []struct {
		name string
		db   DBSpec
		env  []EnvVar
	}{
		{
			name: "postgres",
			db: DBSpec{Name: "postgres", Image: "postgres:16", Port: 5432, DataPath: "/var/lib/postgresql/data",
				Env: []EnvVar{{"POSTGRES_PASSWORD", "snapdb"}, {"POSTGRES_DB", "app"}}},
			env: []EnvVar{{"DATABASE_URL", "postgres://postgres:snapdb@db:5432/app?sslmode=disable"}},
		},
		{
			name: "redis",
			db:   DBSpec{Name: "redis", Image: "redis:7", Port: 6379, DataPath: "/data"},
		},
		{
			name: "mysql",
			db: DBSpec{Name: "mysql", Image: "mysql:8", Port: 3306, DataPath: "/var/lib/mysql",
				Env: []EnvVar{{"MYSQL_ROOT_PASSWORD", "snapdb"}, {"MYSQL_DATABASE", "app"}}},
			env: []EnvVar{{"GREETING", `say "hi"` + "\n"}},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := baseData()
			d.DB = tt.db
			d.App.Env = tt.env
			got, err := RenderPreview(d)
			if err != nil {
				t.Fatalf("RenderPreview() err = %v", err)
			}
			assertManifestShape(t, got)
			golden := filepath.Join("testdata", tt.name+".golden.yaml")
			if *update {
				if err := os.WriteFile(golden, []byte(got), 0o644); err != nil {
					t.Fatal(err)
				}
			}
			want, err := os.ReadFile(golden)
			if err != nil {
				t.Fatalf("read golden (run go test ./internal/kube -update): %v", err)
			}
			if got != string(want) {
				t.Errorf("RenderPreview() mismatch with %s. Run go test ./internal/kube -update and review the diff.\ngot:\n%s", golden, got)
			}
		})
	}
}

// assertManifestShape checks the rendered output has the five expected objects and no tabs.
func assertManifestShape(t *testing.T, out string) {
	t.Helper()
	if strings.Contains(out, "\t") {
		t.Error("manifest contains a tab. YAML forbids tabs for indentation")
	}
	kinds := regexp.MustCompile(`(?m)^kind: (\S+)$`).FindAllStringSubmatch(out, -1)
	var got []string
	for _, k := range kinds {
		got = append(got, k[1])
	}
	want := "Namespace Deployment Service Deployment Service"
	if strings.Join(got, " ") != want {
		t.Errorf("kinds = %v, want %s", got, want)
	}
	if n := strings.Count(out, "\n---\n"); n != 4 {
		t.Errorf("document separators = %d, want 4", n)
	}
}

func TestRenderPreviewInvalid(t *testing.T) {
	validDB := DBSpec{Name: "redis", Image: "redis:7", Port: 6379, DataPath: "/data"}
	tests := []struct {
		name    string
		mutate  func(*ManifestData)
		wantMsg string
	}{
		{name: "empty namespace", mutate: func(d *ManifestData) { d.Namespace = "" }, wantMsg: "namespace"},
		{name: "uppercase namespace", mutate: func(d *ManifestData) { d.Namespace = "Snapdb" }, wantMsg: "namespace"},
		{name: "empty app image", mutate: func(d *ManifestData) { d.App.Image = "" }, wantMsg: "app image"},
		{name: "app port zero", mutate: func(d *ManifestData) { d.App.Port = 0 }, wantMsg: "app port 0"},
		{name: "app port too high", mutate: func(d *ManifestData) { d.App.Port = 70000 }, wantMsg: "app port 70000"},
		{name: "db name with space", mutate: func(d *ManifestData) { d.DB.Name = "my db" }, wantMsg: "db name"},
		{name: "empty db image", mutate: func(d *ManifestData) { d.DB.Image = "" }, wantMsg: "db image"},
		{name: "db port negative", mutate: func(d *ManifestData) { d.DB.Port = -1 }, wantMsg: "db port -1"},
		{name: "relative data path", mutate: func(d *ManifestData) { d.DB.DataPath = "data" }, wantMsg: "data path"},
		{name: "bad app env name", mutate: func(d *ManifestData) { d.App.Env = []EnvVar{{"1BAD", "x"}} }, wantMsg: `env name "1BAD"`},
		{name: "yaml injection in env name", mutate: func(d *ManifestData) { d.DB.Env = []EnvVar{{"A\n  evil: true", "x"}} }, wantMsg: "env name"},
		{
			name:    "all errors are reported together",
			mutate:  func(d *ManifestData) { d.App.Image, d.DB.Image = "", "" },
			wantMsg: "app image is empty\ndb image is empty",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			d := baseData()
			d.DB = validDB
			tt.mutate(&d)
			out, err := RenderPreview(d)
			if !errors.Is(err, ErrInvalidManifest) {
				t.Fatalf("RenderPreview() err = %v, want %v", err, ErrInvalidManifest)
			}
			if !strings.Contains(err.Error(), tt.wantMsg) {
				t.Errorf("err = %q, want contains %q", err, tt.wantMsg)
			}
			if out != "" {
				t.Errorf("output = %q, want empty on error", out)
			}
		})
	}
}
