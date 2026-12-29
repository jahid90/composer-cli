package process

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/jahid90/composer/lib/file"
)

func TestProcessOverrides(t *testing.T) {
	tests := []struct {
		name    string
		args    []string
		want    map[string]string
		wantErr bool
	}{
		{
			name: "empty",
			args: nil,
			want: map[string]string{},
		},
		{
			name: "single and multiple",
			args: []string{"version=4", "port=8080"},
			want: map[string]string{"version": "4", "port": "8080"},
		},
		{
			name:    "missing equals",
			args:    []string{"invalid"},
			wantErr: true,
		},
		{
			name:    "too many equals",
			args:    []string{"a=b=c"},
			wantErr: true,
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			got, err := ProcessOverrides(tc.args)
			if tc.wantErr {
				if err == nil {
					t.Fatalf("ProcessOverrides(%v) expected error, got nil", tc.args)
				}
				return
			}
			if err != nil {
				t.Fatalf("ProcessOverrides(%v) unexpected error: %v", tc.args, err)
			}
			if len(got) != len(tc.want) {
				t.Fatalf("len(got) = %d, want %d", len(got), len(tc.want))
			}
			for k, wantVal := range tc.want {
				if got[k] != wantVal {
					t.Errorf("got[%q] = %v, want %q", k, got[k], wantVal)
				}
			}
		})
	}
}

func TestInterpolate(t *testing.T) {
	vars := &Variables{
		Values: map[interface{}]interface{}{
			"version": 3,
			"port":    9000,
		},
	}

	got, err := Interpolate([]byte("v={{ .Values.version }} p={{ .Values.port }}"), vars)
	if err != nil {
		t.Fatalf("Interpolate unexpected error: %v", err)
	}
	if string(got) != "v=3 p=9000" {
		t.Fatalf("Interpolate = %q, want %q", string(got), "v=3 p=9000")
	}

	if _, err := Interpolate([]byte("{{ .Values.version"), vars); err == nil {
		t.Fatal("Interpolate expected parse error for malformed template, got nil")
	}
}

func TestInterpolateFile(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "template.yaml")
	valsPath := filepath.Join(dir, "values.yaml")

	if err := file.WriteFile(tmplPath, []byte("version: {{ .Values.version }}\nport: {{ .Values.port }}\n")); err != nil {
		t.Fatal(err)
	}
	if err := file.WriteFile(valsPath, []byte("values:\n  version: 3\n  port: 80\n")); err != nil {
		t.Fatal(err)
	}

	got, err := InterpolateFile(tmplPath, valsPath, map[interface{}]interface{}{"version": "4"})
	if err != nil {
		t.Fatalf("InterpolateFile unexpected error: %v", err)
	}
	want := "version: 4\nport: 80\n"
	if string(got) != want {
		t.Fatalf("InterpolateFile = %q, want %q", string(got), want)
	}

	if _, err := InterpolateFile(filepath.Join(dir, "missing.yaml"), valsPath, nil); err == nil {
		t.Fatal("expected error for missing template file")
	}
	if _, err := InterpolateFile(tmplPath, filepath.Join(dir, "missing.yaml"), nil); err == nil || !strings.Contains(err.Error(), "not found") {
		t.Fatalf("expected not found error for missing values file, got %v", err)
	}
}

func TestInterpolateFileNestedYAMLAndSlices(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "template.yaml")
	valsPath := filepath.Join(dir, "values.yaml")

	tmpl := "host: {{ .Values.server.host }}\nport: {{ .Values.server.port }}\ntags:{{ range .Values.tags }} {{ . }}{{ end }}\n"
	vals := "values:\n  server:\n    host: localhost\n    port: 8443\n  tags:\n    - web\n    - api\n"

	if err := file.WriteFile(tmplPath, []byte(tmpl)); err != nil {
		t.Fatal(err)
	}
	if err := file.WriteFile(valsPath, []byte(vals)); err != nil {
		t.Fatal(err)
	}

	got, err := InterpolateFile(tmplPath, valsPath, nil)
	if err != nil {
		t.Fatalf("InterpolateFile unexpected error: %v", err)
	}
	want := "host: localhost\nport: 8443\ntags: web api\n"
	if string(got) != want {
		t.Fatalf("InterpolateFile = %q, want %q", string(got), want)
	}
}

func TestInterpolateFileMalformedYAML(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join(dir, "template.yaml")
	valsPath := filepath.Join(dir, "values.yaml")

	if err := file.WriteFile(tmplPath, []byte("version: {{ .Values.version }}\n")); err != nil {
		t.Fatal(err)
	}
	if err := file.WriteFile(valsPath, []byte("values:\n  version: [unclosed\n")); err != nil {
		t.Fatal(err)
	}

	if _, err := InterpolateFile(tmplPath, valsPath, nil); err == nil {
		t.Fatal("InterpolateFile expected error for malformed YAML, got nil")
	}
}
