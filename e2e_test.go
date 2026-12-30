package main_test

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

var testBinary string

func TestMain(m *testing.M) {
	tmpDir, err := os.MkdirTemp("", "composer-e2e-*")
	if err != nil {
		fmt.Fprintf(os.Stderr, "failed to create temp dir: %v\n", err)
		os.Exit(1)
	}
	testBinary = filepath.Join(tmpDir, "composer")
	build := exec.Command("go", "build", "-o", testBinary, ".")
	if out, err := build.CombinedOutput(); err != nil {
		fmt.Fprintf(os.Stderr, "failed to build composer binary: %v\n%s\n", err, out)
		os.RemoveAll(tmpDir)
		os.Exit(1)
	}
	code := m.Run()
	os.RemoveAll(tmpDir)
	os.Exit(code)
}

func runComposer(t *testing.T, dir string, args ...string) (string, string, int) {
	t.Helper()
	cmd := exec.Command(testBinary, args...)
	cmd.Dir = dir

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr
	err := cmd.Run()
	exitCode := 0
	if err != nil {
		var exitErr *exec.ExitError
		if !errors.As(err, &exitErr) {
			t.Fatalf("failed to execute binary: %v", err)
		}
		exitCode = exitErr.ExitCode()
	}
	return stdout.String(), stderr.String(), exitCode
}

func mustRead(t *testing.T, path string) []byte {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return data
}

func mustWrite(t *testing.T, path string, data []byte) {
	t.Helper()
	if err := os.WriteFile(path, data, 0o600); err != nil {
		t.Fatalf("write %s: %v", path, err)
	}
}

func TestE2EMetadataAndHelp(t *testing.T) {
	dir := t.TempDir()

	stdout, stderr, code := runComposer(t, dir, "--help")
	if code != 0 {
		t.Fatalf("--help exited %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"composer", "compose", "docker"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("--help missing %q:\n%s", want, stdout)
		}
	}

	stdout, stderr, code = runComposer(t, dir, "--version")
	if code != 0 || !strings.Contains(stdout, "0.1.0") {
		t.Fatalf("--version failed: code=%d stdout=%q stderr=%q", code, stdout, stderr)
	}

	stdout, stderr, code = runComposer(t, dir, "compose", "--help")
	if code != 0 {
		t.Fatalf("compose --help exited %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"--in", "--values", "--out", "--set"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("compose --help missing %q:\n%s", want, stdout)
		}
	}

	stdout, stderr, code = runComposer(t, dir, "docker", "--help")
	if code != 0 {
		t.Fatalf("docker --help exited %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"--set", "-s"} {
		if !strings.Contains(stdout, want) {
			t.Fatalf("docker --help missing %q:\n%s", want, stdout)
		}
	}
}

func TestE2EComposeStdoutAndFileFlows(t *testing.T) {
	dir := t.TempDir()
	tmplPath := filepath.Join("test-data", "template.yaml")
	valsPath := filepath.Join("test-data", "values.yaml")
	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	tmplAbs := filepath.Join(repoRoot, tmplPath)
	valsAbs := filepath.Join(repoRoot, valsPath)

	defaultOut, stderr, code := runComposer(t, dir, "compose", "--in", tmplAbs, "--values", valsAbs)
	if code != 0 {
		t.Fatalf("compose stdout exited %d, stderr=%s", code, stderr)
	}
	for _, want := range []string{"version: 3", "PORT=80 yarn start"} {
		if !strings.Contains(defaultOut, want) {
			t.Fatalf("compose stdout missing %q:\n%s", want, defaultOut)
		}
	}

	outPath := filepath.Join(dir, "composed.yaml")
	stdout, stderr, code := runComposer(t, dir, "compose", "--in", tmplAbs, "--values", valsAbs, "--set", "version=4", "--set", "port=9090", "--out", outPath)
	if code != 0 {
		t.Fatalf("compose --out exited %d, stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("expected empty stdout when --out is set, got %q", stdout)
	}
	got := string(mustRead(t, outPath))
	for _, want := range []string{"version: 4", "PORT=9090 yarn start"} {
		if !strings.Contains(got, want) {
			t.Fatalf("composed file missing %q:\n%s", want, got)
		}
	}

	// Stateful overwrite of the same output path with shorter overrides.
	stdout, stderr, code = runComposer(t, dir, "compose", "--in", tmplAbs, "--values", valsAbs, "--set", "version=5", "--out", outPath)
	if code != 0 {
		t.Fatalf("compose overwrite exited %d, stderr=%s", code, stderr)
	}
	if stdout != "" {
		t.Fatalf("expected empty stdout on overwrite with --out, got %q", stdout)
	}
	got = strings.TrimSpace(string(mustRead(t, outPath)))
	wantOverwritten := strings.TrimSpace(strings.Replace(defaultOut, "version: 3", "version: 5", 1))
	if got != wantOverwritten {
		t.Fatalf("overwritten output mismatch:\ngot:\n%q\nwant:\n%q", got, wantOverwritten)
	}

	// Nested YAML map and slice interpolation.
	nestedTmpl := filepath.Join(dir, "nested.tmpl")
	nestedVals := filepath.Join(dir, "nested.yaml")
	mustWrite(t, nestedTmpl, []byte("host: {{ .Values.server.host }}\ntags:{{ range .Values.tags }} {{ . }}{{ end }}\n"))
	mustWrite(t, nestedVals, []byte("values:\n  server:\n    host: 127.0.0.1\n  tags:\n    - web\n    - api\n"))
	stdout, stderr, code = runComposer(t, dir, "compose", "--in", nestedTmpl, "--values", nestedVals)
	if code != 0 {
		t.Fatalf("compose nested exited %d, stderr=%s", code, stderr)
	}
	if strings.TrimSpace(stdout) != "host: 127.0.0.1\ntags: web api" {
		t.Fatalf("unexpected nested output: %q", stdout)
	}
}

func TestE2EDockerSubcommandFlow(t *testing.T) {
	repoRoot, err := os.Getwd()
	if err != nil {
		t.Fatalf("getwd: %v", err)
	}
	dir := t.TempDir()
	mustWrite(t, filepath.Join(dir, "template.yaml"), mustRead(t, filepath.Join(repoRoot, "test-data", "template.yaml")))
	mustWrite(t, filepath.Join(dir, "values.yaml"), mustRead(t, filepath.Join(repoRoot, "test-data", "values.yaml")))
	wantCompose := strings.TrimSpace(string(mustRead(t, filepath.Join(repoRoot, "test-data", "docker-compose.yaml"))))
	outPath := filepath.Join(dir, "docker-compose.yaml")

	stdout, stderr, code := runComposer(t, dir, "docker")
	if code != 0 || stdout != "" {
		t.Fatalf("docker default failed: code=%d stdout=%q stderr=%s", code, stdout, stderr)
	}
	got := string(mustRead(t, outPath))
	if !strings.Contains(got, "version: 3") || !strings.Contains(got, "PORT=80 yarn start") {
		t.Fatalf("unexpected default docker-compose.yaml:\n%s", got)
	}

	stdout, stderr, code = runComposer(t, dir, "docker", "--set", "port=3000")
	if code != 0 || stdout != "" {
		t.Fatalf("docker --set port=3000 failed: code=%d stdout=%q stderr=%s", code, stdout, stderr)
	}
	if strings.TrimSpace(string(mustRead(t, outPath))) != wantCompose {
		t.Fatalf("docker-compose.yaml mismatch:\ngot:\n%s\nwant:\n%s", mustRead(t, outPath), wantCompose)
	}

	stdout, stderr, code = runComposer(t, dir, "docker", "-s", "port=4000", "-s", "version=5")
	if code != 0 || stdout != "" {
		t.Fatalf("docker -s failed: code=%d stdout=%q stderr=%s", code, stdout, stderr)
	}
	got = string(mustRead(t, outPath))
	if !strings.Contains(got, "version: 5") || !strings.Contains(got, "PORT=4000 yarn start") {
		t.Fatalf("unexpected short-alias docker-compose.yaml:\n%s", got)
	}
}

func TestE2EErrorPaths(t *testing.T) {
	dir := t.TempDir()
	validTmpl := filepath.Join(dir, "template.yaml")
	validVals := filepath.Join(dir, "values.yaml")
	badTmpl := filepath.Join(dir, "bad.tmpl")
	badVals := filepath.Join(dir, "bad.yaml")
	mustWrite(t, validTmpl, []byte("version: {{ .Values.version }}\n"))
	mustWrite(t, validVals, []byte("values:\n  version: 3\n"))
	mustWrite(t, badTmpl, []byte("{{ .Values.version"))
	mustWrite(t, badVals, []byte("values:\n  version: [unclosed\n"))

	execErrTmpl := filepath.Join(dir, "execerr.tmpl")
	tmplOnlyDir := t.TempDir()
	mustWrite(t, execErrTmpl, []byte("{{ call .Values.version }}"))
	mustWrite(t, filepath.Join(tmplOnlyDir, "template.yaml"), []byte("version: {{ .Values.version }}\n"))

	cases := []struct {
		name string
		dir  string
		args []string
		want string
	}{
		{"missing in", dir, []string{"compose", "--values", validVals}, `Required flag "in" not set`},
		{"missing values", dir, []string{"compose", "--in", validTmpl}, `Required flag "values" not set`},
		{"missing template file", dir, []string{"compose", "--in", filepath.Join(dir, "no.yaml"), "--values", validVals}, "error: file not found"},
		{"missing values file", dir, []string{"compose", "--in", validTmpl, "--values", filepath.Join(dir, "no.yaml")}, "error: file not found"},
		{"malformed yaml", dir, []string{"compose", "--in", validTmpl, "--values", badVals}, "yaml:"},
		{"malformed template", dir, []string{"compose", "--in", badTmpl, "--values", validVals}, "template:"},
		{"template execute error", dir, []string{"compose", "--in", execErrTmpl, "--values", validVals}, "template:"},
		{"invalid override no eq", dir, []string{"compose", "--in", validTmpl, "--values", validVals, "--set", "bad_override"}, "invalid value override"},
		{"invalid override multi eq", dir, []string{"compose", "--in", validTmpl, "--values", validVals, "--set", "a=b=c"}, "invalid value override"},
		{"unwritable out", dir, []string{"compose", "--in", validTmpl, "--values", validVals, "--out", filepath.Join(dir, "nope", "out.yaml")}, "error: failed to write"},
		{"docker missing template", t.TempDir(), []string{"docker"}, "error: file not found"},
		{"docker missing values", tmplOnlyDir, []string{"docker"}, "error: file not found"},
		{"docker invalid override", dir, []string{"docker", "-s", "bad_override"}, "invalid value override"},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			_, stderr, code := runComposer(t, tc.dir, tc.args...)
			if code == 0 {
				t.Fatalf("%s: expected non-zero exit, got 0 (stderr=%q)", tc.name, stderr)
			}
			if !strings.Contains(stderr, tc.want) {
				t.Fatalf("%s: stderr missing %q:\n%s", tc.name, tc.want, stderr)
			}
		})
	}
}
