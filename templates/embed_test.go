package templates

import (
	"strings"
	"testing"
	"text/template"
)

func TestPreviewRenders(t *testing.T) {
	tests := []struct {
		name      string
		namespace string
		want      string
	}{
		{name: "basic", namespace: "snapdb-abc", want: "name: snapdb-abc"},
		{name: "dashed", namespace: "snapdb-my-app", want: "name: snapdb-my-app"},
	}
	tmpl, err := template.New("preview").Option("missingkey=error").Parse(Preview)
	if err != nil {
		t.Fatalf("parse: %v", err)
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var b strings.Builder
			if err := tmpl.Execute(&b, map[string]string{"Namespace": tt.namespace}); err != nil {
				t.Fatalf("execute: %v", err)
			}
			if !strings.Contains(b.String(), tt.want) {
				t.Errorf("output = %q, want contains %q", b.String(), tt.want)
			}
		})
	}
}
