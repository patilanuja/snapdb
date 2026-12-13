// Package templates embeds the Kubernetes manifest templates.
package templates

import _ "embed"

// Preview is the raw preview.yaml.tmpl manifest template.
//
//go:embed preview.yaml.tmpl
var Preview string
