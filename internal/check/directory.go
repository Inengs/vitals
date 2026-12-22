package check

import (
	"context"
	"fmt"
	"os"
)

// directoryCheck verifies a path exists and is a directory.
type directoryCheck struct {
	path string
}

func init() {
	RegisterWithFields("directory_exists", []string{"path"}, func(cfg map[string]any) (Check, error) {
		path, err := strField(cfg, "path")
		if err != nil {
			return nil, fmt.Errorf("directory_exists: %w", err)
		}
		if path == "" {
			return nil, fmt.Errorf("directory_exists: missing %q", "path")
		}
		return &directoryCheck{path: path}, nil
	})
}

func (d *directoryCheck) Run(ctx context.Context) Result {
	if err := ctx.Err(); err != nil {
		return Result{Name: d.path, Status: Fail, Message: err.Error()}
	}

	info, err := os.Stat(d.path)
	switch {
	case err == nil && info.IsDir():
		return Result{Name: d.path, Status: Pass, Message: "exists"}
	case err == nil:
		return Result{Name: d.path, Status: Fail, Message: "expected directory, found file"}
	case os.IsNotExist(err):
		return Result{Name: d.path, Status: Fail, Message: "missing"}
	default:
		return Result{Name: d.path, Status: Fail, Message: fmt.Sprintf("could not access path: %v", err)}
	}
}
