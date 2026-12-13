package kube

import (
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"text/template"

	"github.com/patilanuja/snapdb/templates"
)

// ErrInvalidManifest is returned when manifest data fails validation.
var ErrInvalidManifest = errors.New("invalid manifest data")

// EnvVar is a container environment variable.
type EnvVar struct {
	Name  string
	Value string
}

// AppSpec describes the app container.
type AppSpec struct {
	Image string
	Port  int
	Env   []EnvVar // Extra env. DB_HOST and DB_PORT are always set.
}

// DBSpec describes the database container.
type DBSpec struct {
	Name     string // Container name and component label, for example postgres.
	Image    string
	Port     int
	DataPath string // Mount path for the emptyDir data volume.
	Env      []EnvVar
}

// ManifestData is the input to the preview manifest template.
type ManifestData struct {
	Namespace string
	App       AppSpec
	DB        DBSpec
}

var (
	dnsLabel = regexp.MustCompile(`^[a-z0-9]([a-z0-9-]{0,61}[a-z0-9])?$`)
	envName  = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

	previewTmpl = template.Must(template.New("preview").
			Option("missingkey=error").
			Funcs(template.FuncMap{"quote": strconv.Quote}).
			Parse(templates.Preview))
)

// RenderPreview validates d and renders the preview manifest as multi-document YAML.
func RenderPreview(d ManifestData) (string, error) {
	if err := d.validate(); err != nil {
		return "", fmt.Errorf("render preview manifest: %w", err)
	}
	var b strings.Builder
	if err := previewTmpl.Execute(&b, d); err != nil {
		return "", fmt.Errorf("render preview manifest: %w", err)
	}
	return b.String(), nil
}

func (d ManifestData) validate() error {
	var errs []error
	if !dnsLabel.MatchString(d.Namespace) {
		errs = append(errs, fmt.Errorf("namespace %q is not a DNS label", d.Namespace))
	}
	if d.App.Image == "" {
		errs = append(errs, errors.New("app image is empty"))
	}
	if !validPort(d.App.Port) {
		errs = append(errs, fmt.Errorf("app port %d is out of range", d.App.Port))
	}
	if !dnsLabel.MatchString(d.DB.Name) {
		errs = append(errs, fmt.Errorf("db name %q is not a DNS label", d.DB.Name))
	}
	if d.DB.Image == "" {
		errs = append(errs, errors.New("db image is empty"))
	}
	if !validPort(d.DB.Port) {
		errs = append(errs, fmt.Errorf("db port %d is out of range", d.DB.Port))
	}
	if !strings.HasPrefix(d.DB.DataPath, "/") {
		errs = append(errs, fmt.Errorf("db data path %q is not absolute", d.DB.DataPath))
	}
	for _, e := range append(append([]EnvVar(nil), d.App.Env...), d.DB.Env...) {
		if !envName.MatchString(e.Name) {
			errs = append(errs, fmt.Errorf("env name %q is invalid", e.Name))
		}
	}
	if len(errs) > 0 {
		return fmt.Errorf("%w: %w", ErrInvalidManifest, errors.Join(errs...))
	}
	return nil
}

func validPort(p int) bool { return p >= 1 && p <= 65535 }
