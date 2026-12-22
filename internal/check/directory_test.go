package check

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestDirectoryCheck(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "file.txt")
	if err := os.WriteFile(file, []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	tests := []struct {
		name   string
		path   string
		status Status
	}{
		{"existing_directory", dir, Pass},
		{"regular_file", file, Fail},
		{"missing", filepath.Join(dir, "nope"), Fail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			c := &directoryCheck{path: tt.path}
			got := c.Run(context.Background())
			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}

func TestDirectoryCheckFactory(t *testing.T) {
	if _, err := Build("directory_exists", map[string]any{}); err == nil {
		t.Error("expected error for missing path")
	}
	if _, err := Build("directory_exists", map[string]any{"path": 42}); err == nil {
		t.Error("expected error for non-string path")
	}
}
