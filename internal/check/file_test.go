package check

import (
	"context"
	"os"
	"path/filepath"
	"runtime"
	"testing"
)

func TestFileCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "test.txt")

	if err := os.WriteFile(file, []byte("hello"), 0644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		path   string
		status Status
	}{
		{"existing_file", file, Pass},
		{"missing_file", filepath.Join(dir, "missing.txt"), Fail},
		{"directory", dir, Fail},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &fileCheck{path: tt.path}
			got := c.Run(context.Background())

			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}

func TestFileCheckExecutable(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("POSIX permission bits unavailable")
	}

	dir := t.TempDir()
	file := filepath.Join(dir, "tool.sh")
	if err := os.WriteFile(file, []byte("#!/bin/sh\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &fileCheck{path: file, executable: true}
	if got := c.Run(context.Background()); got.Status != Fail {
		t.Errorf("0644 with executable=true: got %v, want Fail", got.Status)
	}

	if err := os.Chmod(file, 0o755); err != nil {
		t.Fatal(err)
	}
	if got := c.Run(context.Background()); got.Status != Pass {
		t.Errorf("0755 with executable=true: got %v, want Pass", got.Status)
	}

	if _, err := Build("file_exists", map[string]any{"path": file, "executable": "yes"}); err == nil {
		t.Error("expected error for non-boolean executable")
	}
}

func TestFileFixCopiesInsideProject(t *testing.T) {
	project := t.TempDir()
	t.Chdir(project)

	if err := os.WriteFile(".env.example", []byte("TOKEN=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &fileCheck{path: "sub/.env", copyFrom: ".env.example"}
	if err := c.Fix(context.Background()); err != nil {
		t.Fatalf("Fix() error = %v", err)
	}

	got, err := os.ReadFile(filepath.Join(project, "sub", ".env"))
	if err != nil {
		t.Fatal(err)
	}
	if string(got) != "TOKEN=1\n" {
		t.Errorf("copied contents = %q, want TOKEN=1", got)
	}
}

func TestFileFixRejectsSymlinkedParentOutsideProject(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("needs symlink privileges")
	}

	project := t.TempDir()
	outside := t.TempDir()
	t.Chdir(project)

	if err := os.Symlink(outside, filepath.Join(project, "link")); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(".env.example", []byte("TOKEN=1\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	c := &fileCheck{path: "link/.env", copyFrom: ".env.example"}
	if err := c.Fix(context.Background()); err == nil {
		t.Fatal("expected Fix to reject symlinked destination parent")
	}
	if _, err := os.Stat(filepath.Join(outside, ".env")); !os.IsNotExist(err) {
		t.Fatalf("Fix wrote outside the project (stat err = %v)", err)
	}
}
