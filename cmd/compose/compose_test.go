package compose

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v2"
)

func TestComposeCmdIntegration(t *testing.T) {
	outPath := filepath.Join(t.TempDir(), "composed.yaml")

	app := cli.NewApp()
	app.Commands = []*cli.Command{Cmd()}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--out", outPath,
		"--set", "version=4",
	}

	if err := app.Run(args); err != nil {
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
	app := cli.NewApp()
	app.Commands = []*cli.Command{Cmd()}

	args := []string{
		"composer",
		"compose",
		"--in", "../../test-data/template.yaml",
		"--values", "../../test-data/values.yaml",
		"--set", "bad_override",
	}

	if err := app.Run(args); err == nil {
		t.Fatal("expected error for invalid --set override, got nil")
	}
}
