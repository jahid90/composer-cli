package docker

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/urfave/cli/v3"
)

func setupDockerWorkdir(t *testing.T) ([]byte, string) {
	t.Helper()

	templateData, err := os.ReadFile("../../test-data/template.yaml")
	if err != nil {
		t.Fatalf("read template.yaml: %v", err)
	}
	valuesData, err := os.ReadFile("../../test-data/values.yaml")
	if err != nil {
		t.Fatalf("read values.yaml: %v", err)
	}
	wantCompose, err := os.ReadFile("../../test-data/docker-compose.yaml")
	if err != nil {
		t.Fatalf("read docker-compose.yaml: %v", err)
	}

	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "template.yaml"), templateData, 0644); err != nil {
		t.Fatalf("write template.yaml: %v", err)
	}
	if err := os.WriteFile(filepath.Join(dir, "values.yaml"), valuesData, 0644); err != nil {
		t.Fatalf("write values.yaml: %v", err)
	}

	t.Chdir(dir)
	return wantCompose, dir
}

func TestDockerCmdIntegration(t *testing.T) {
	want, dir := setupDockerWorkdir(t)

	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{"composer", "docker", "--set", "port=3000"}
	if err := app.Run(context.Background(), args); err != nil {
		t.Fatalf("app.Run(%v) unexpected error: %v", args, err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
	if err != nil {
		t.Fatalf("read generated docker-compose.yaml: %v", err)
	}
	if strings.TrimSpace(string(got)) != strings.TrimSpace(string(want)) {
		t.Fatalf("docker-compose.yaml =\n%q\nwant:\n%q", string(got), string(want))
	}
}

func TestDockerCmdShortAliasMultipleOverrides(t *testing.T) {
	_, dir := setupDockerWorkdir(t)

	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{"composer", "docker", "-s", "port=4000", "-s", "version=5"}
	if err := app.Run(context.Background(), args); err != nil {
		t.Fatalf("app.Run(%v) unexpected error: %v", args, err)
	}

	got, err := os.ReadFile(filepath.Join(dir, "docker-compose.yaml"))
	if err != nil {
		t.Fatalf("read generated docker-compose.yaml: %v", err)
	}
	out := string(got)
	if !strings.Contains(out, "version: 5") {
		t.Errorf("expected version: 5 in docker-compose.yaml, got %q", out)
	}
	if !strings.Contains(out, "PORT=4000 yarn start") {
		t.Errorf("expected PORT=4000 yarn start in docker-compose.yaml, got %q", out)
	}
}

func TestDockerCmdInvalidOverride(t *testing.T) {
	setupDockerWorkdir(t)

	app := &cli.Command{
		Name:     "composer",
		Commands: []*cli.Command{Cmd()},
	}

	args := []string{"composer", "docker", "--set", "bad_override"}
	if err := app.Run(context.Background(), args); err == nil {
		t.Fatal("expected error for invalid --set override, got nil")
	}
}
