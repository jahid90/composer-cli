package compose

import (
	"bytes"
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func TestComposeCmdIntegration(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "composed.yaml")

	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--out", outPath,
		"--set", "version=4",
	}

	if err := app.Run(context.Background(), args); err != nil {
		t.Fatalf("app.Run(%v) unexpected error: %v", args, err)
	}

	got, err := os.ReadFile(outPath)
	if err != nil {
		t.Fatalf("os.ReadFile(%q) error: %v", outPath, err)
	}

	want, err := os.ReadFile("../../test-data/generated.yaml")
	if err != nil {
		t.Fatalf("os.ReadFile(generated.yaml) error: %v", err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
		t.Fatalf("composed output =\n%q\nwant:\n%q", string(got), string(want))
	}
}

func TestComposeCmdInvalidOverride(t *testing.T) {
	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--set", "bad_override",
	}

	if err := app.Run(context.Background(), args); err == nil {
		t.Fatal("expected error for invalid --set override, got nil")
	}
}

func TestComposeCmdStdoutAndMultipleOverrides(t *testing.T) {
	var buf bytes.Buffer
	app := &cli.Command{
		Name:     "composer",
		Writer:   &buf,
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--set", "version=4",
		"--set", "port=9090",
	}

	if err := app.Run(context.Background(), args); err != nil {
		t.Fatalf("app.Run(%v) unexpected error: %v", args, err)
	}

	out := buf.String()
	if !strings.Contains(out, "version: 4") {
		t.Errorf("expected version: 4 in stdout, got %q", out)
	}
	if !strings.Contains(out, "PORT=9090 yarn start") {
		t.Errorf("expected PORT=9090 yarn start in stdout, got %q", out)
	}
}

func TestComposeCmdMissingRequiredFlags(t *testing.T) {
	cases := []struct {
		name string
		args []string
	}{
		{
			name: "missing in",
			args: []string{"composer", "compose", "--values", "../../test-data/values.yaml"},
		},
		{
			name: "missing values",
			args: []string{"composer", "compose", "--in", "../../test-data/template.yaml"},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			app := &cli.Command{
				Name:     "composer",
				Commands: []*cli.Command{Cmd()},
			}
			if err := app.Run(context.Background(), tc.args); err == nil {
				t.Fatalf("app.Run(%v) expected error for missing required flag, got nil", tc.args)
			}
		})
	}
}

func TestComposeCmdInvalidOutPath(t *testing.T) {
	badOut := filepath.Join(t.TempDir(), "nonexistent-dir", "composed.yaml")
	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--out", badOut,
	}

	if err := app.Run(context.Background(), args); err == nil {
		t.Fatalf("app.Run(%v) expected error for invalid --out path, got nil", args)
	}
}
