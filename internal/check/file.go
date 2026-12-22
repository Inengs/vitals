package check

import (
	"context"
	"errors"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"strings"
)

// maxCopyBytes caps the size of a file that copy_from will copy.
const maxCopyBytes = 1 << 20 // 1 MiB

type fileCheck struct {
	path       string // the file path to verify
	fix        string // optional shell command to create the file
	copyFrom   string // optional: file to copy from when path is missing
	executable bool   // optional: also require an execute permission bit
}

func init() {
	RegisterWithFields("file_exists", []string{"path", "fix", "copy_from", "executable"}, func(cfg map[string]any) (Check, error) {
		path, err := strField(cfg, "path")
		if err != nil {
			return nil, fmt.Errorf("file_exists: %w", err)
		}
		if path == "" {
			return nil, fmt.Errorf("file_exists: missing %q", "path")
		}

		fix, err := strField(cfg, "fix")
		if err != nil {
			return nil, fmt.Errorf("file_exists: %w", err)
		}
		copyFrom, err := strField(cfg, "copy_from")
		if err != nil {
			return nil, fmt.Errorf("file_exists: %w", err)
		}

		executable := false
		if raw, present := cfg["executable"]; present && raw != nil {
			value, ok := raw.(bool)
			if !ok {
				return nil, fmt.Errorf("file_exists: executable must be a boolean")
			}
			executable = value
		}

		return &fileCheck{
			path:       path,
			fix:        fix,
			copyFrom:   copyFrom,
			executable: executable,
		}, nil
	})
}

func (f *fileCheck) Run(ctx context.Context) Result {
	// Stop immediately if the context has been cancelled.
	if err := ctx.Err(); err != nil {
		return Result{
			Name:    f.path,
			Status:  Fail,
			Message: err.Error(),
		}
	}

	info, err := os.Stat(f.path)

	if err == nil {
		if info.IsDir() {
			return Result{
				Name:    f.path,
				Status:  Fail,
				Message: "expected file, found directory",
			}
		}

		if f.executable && info.Mode().Perm()&0o111 == 0 {
			return Result{
				Name:    f.path,
				Status:  Fail,
				Message: "exists but is not executable",
			}
		}

		return Result{
			Name:    f.path,
			Status:  Pass,
			Message: "exists",
		}
	}

	if os.IsNotExist(err) {
		result := Result{
			Name:    f.path,
			Status:  Fail,
			Message: "missing",
			FixHint: f.fix,
		}

		// A built-in copy needs no shell, so it is safe to offer.
		if f.copyFrom != "" {
			result.Fixable = true
			result.FixHint = fmt.Sprintf("cp %s %s", f.copyFrom, f.path)
		}

		return result
	}

	return Result{
		Name:    f.path,
		Status:  Fail,
		Message: fmt.Sprintf("could not access path: %v", err),
	}
}

// Fix creates the missing file by copying copy_from. It never overwrites an
// existing file and only touches paths inside the project directory.
func (f *fileCheck) Fix(ctx context.Context) error {
	if err := ctx.Err(); err != nil {
		return err
	}

	if f.copyFrom == "" {
		return errors.New("no copy_from configured")
	}

	if !filepath.IsLocal(f.path) || !filepath.IsLocal(f.copyFrom) {
		return errors.New("path and copy_from must be relative paths inside the project")
	}

	// IsLocal is lexical: a symlinked parent directory (e.g. committed in
	// the repo) could still point the destination outside the project.
	if err := ensureWithinProject(f.path); err != nil {
		return err
	}

	// Lstat does not follow symlinks, so this rejects symlinks and directories.
	info, err := os.Lstat(f.copyFrom)
	if err != nil {
		return err
	}
	if !info.Mode().IsRegular() {
		return fmt.Errorf("%s is not a regular file", f.copyFrom)
	}
	if info.Size() > maxCopyBytes {
		return fmt.Errorf("%s is larger than %d bytes", f.copyFrom, maxCopyBytes)
	}

	src, err := os.Open(f.copyFrom)
	if err != nil {
		return err
	}
	defer src.Close()

	if err := os.MkdirAll(filepath.Dir(f.path), 0o755); err != nil {
		return err
	}

	// O_EXCL fails if the destination already exists, so nothing is overwritten.
	dst, err := os.OpenFile(f.path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o600)
	if err != nil {
		return err
	}

	if _, err := io.Copy(dst, io.LimitReader(src, maxCopyBytes)); err != nil {
		dst.Close()
		os.Remove(f.path)
		return err
	}

	if err := dst.Close(); err != nil {
		os.Remove(f.path)
		return err
	}

	return nil
}

// ensureWithinProject resolves symlinks in the existing ancestors of path
// and reports an error if the result would land outside the current
// directory. Nonexistent trailing components are appended unresolved, as
// MkdirAll will create them under the resolved ancestor.
func ensureWithinProject(path string) error {
	wd, err := filepath.Abs(".")
	if err != nil {
		return err
	}
	root, err := filepath.EvalSymlinks(wd)
	if err != nil {
		return err
	}

	absDir, err := filepath.Abs(filepath.Dir(path))
	if err != nil {
		return err
	}

	var suffix []string
	for {
		if _, err := os.Lstat(absDir); err == nil {
			break
		}
		suffix = append([]string{filepath.Base(absDir)}, suffix...)
		parent := filepath.Dir(absDir)
		if parent == absDir {
			return fmt.Errorf("%s: no existing ancestor directory", path)
		}
		absDir = parent
	}

	resolved, err := filepath.EvalSymlinks(absDir)
	if err != nil {
		return err
	}
	target := filepath.Join(append([]string{resolved}, suffix...)...)

	if target != root && !strings.HasPrefix(target, root+string(filepath.Separator)) {
		return fmt.Errorf("%s resolves outside the project directory", path)
	}
	return nil
}
