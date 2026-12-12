package file

import (
	"os"
	"path/filepath"
	"testing"
)

func TestWriteAndReadFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "sample.txt")
	want := []byte("hello composer\nline two\n")

	if err := WriteFile(path, want); err != nil {
		t.Fatalf("WriteFile(%q) unexpected error: %v", path, err)
	}

	got, err := ReadFile(path)
	if err != nil {
		t.Fatalf("ReadFile(%q) unexpected error: %v", path, err)
	}
	if string(got) != string(want) {
		t.Fatalf("ReadFile(%q) = %q, want %q", path, string(got), string(want))
	}
}

func TestReadFileNotFound(t *testing.T) {
	missing := filepath.Join(t.TempDir(), "does-not-exist.yaml")
	if _, err := ReadFile(missing); err == nil {
		t.Fatalf("ReadFile(%q) expected error for missing file, got nil", missing)
	}
}

func TestWriteFileInvalidPath(t *testing.T) {
	badPath := filepath.Join(t.TempDir(), "nonexistent-dir", "out.txt")
	if err := WriteFile(badPath, []byte("data")); err == nil {
		t.Fatalf("WriteFile(%q) expected error for invalid directory, got nil", badPath)
	}
	if _, err := os.Stat(badPath); !os.IsNotExist(err) {
		t.Fatalf("expected %q not to exist after failed write", badPath)
	}
}
