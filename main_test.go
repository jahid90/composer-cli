package main

import (
	"bytes"
	"context"
	"strings"
	"testing"
)

func TestNewAppMetadataAndSubcommands(t *testing.T) {
	app := newApp()

	if app.Name != "composer" {
		t.Errorf("app.Name = %q, want %q", app.Name, "composer")
	}
	if app.Version != "0.1.0" {
		t.Errorf("app.Version = %q, want %q", app.Version, "0.1.0")
	}

	found := make(map[string]bool)
	for _, c := range app.Commands {
		found[c.Name] = true
	}
	for _, want := range []string{"compose", "docker"} {
		if !found[want] {
			t.Errorf("expected subcommand %q to be registered", want)
		}
	}
}

func TestNewAppVersionFlag(t *testing.T) {
	var buf bytes.Buffer
	app := newApp()
	app.Writer = &buf

	if err := app.Run(context.Background(), []string{"composer", "--version"}); err != nil {
		t.Fatalf("app.Run(--version) unexpected error: %v", err)
	}
	if !strings.Contains(buf.String(), "0.1.0") {
		t.Fatalf("expected version 0.1.0 in output, got %q", buf.String())
	}
}

func TestNewAppComposeSubcommand(t *testing.T) {
	var buf bytes.Buffer
	app := newApp()
	app.Writer = &buf

	args := []string{
		"composer",
		"compose",
		"--in", "test-data/template.yaml",
		"--values", "test-data/values.yaml",
		"--set", "version=4",
	}
	if err := app.Run(context.Background(), args); err != nil {
		t.Fatalf("app.Run(%v) unexpected error: %v", args, err)
	}
	if !strings.Contains(buf.String(), "version: 4") {
		t.Fatalf("expected version: 4 in compose output, got %q", buf.String())
	}
}
