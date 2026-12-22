package check

import (
	"context"
	"fmt"
	"os/exec"
	"strings"

	"github.com/Masterminds/semver/v3"
)

// binaryCheck verifies a binary is on PATH and optionally meets a version constraint.
type binaryCheck struct {
	name        string
	version     string
	versionArgs []string
}

func init() {
	RegisterWithFields("binary", []string{"name", "version", "version_args"}, func(cfg map[string]any) (Check, error) {
		name, err := strField(cfg, "name")
		if err != nil {
			return nil, fmt.Errorf("binary: %w", err)
		}
		if strings.TrimSpace(name) == "" {
			return nil, fmt.Errorf("binary: missing or invalid name")
		}

		version, err := strField(cfg, "version")
		if err != nil {
			return nil, fmt.Errorf("binary: %w", err)
		}

		if version != "" {
			if _, err := semver.NewConstraint(version); err != nil {
				return nil, fmt.Errorf("binary: invalid version constraint %q: %w", version, err)
			}
		}

		var versionArgs []string

		if raw, present := cfg["version_args"]; present && raw != nil {
			switch args := raw.(type) {
			case []string:
				versionArgs = append(versionArgs, args...)
			case []any:
				for _, arg := range args {
					value, ok := arg.(string)
					if !ok {
						return nil, fmt.Errorf("binary: version_args must contain strings")
					}

					versionArgs = append(versionArgs, value)
				}
			default:
				return nil, fmt.Errorf("binary: version_args must be a list of strings")
			}
		}

		return &binaryCheck{
			name:        name,
			version:     version,
			versionArgs: versionArgs,
		}, nil
	})
}

func (b *binaryCheck) Run(ctx context.Context) Result {
	// 1. Validate the version constraint.
	var constraint *semver.Constraints

	if b.version != "" {
		var err error

		constraint, err = semver.NewConstraint(b.version)
		if err != nil {
			return Result{
				Name:    b.name,
				Status:  Fail,
				Message: fmt.Sprintf("invalid version constraint %q: %v", b.version, err),
			}
		}
	}

	// 2. Find the binary on PATH.
	path, err := exec.LookPath(b.name)
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Fail,
			Message: "not installed (not on PATH)",
		}
	}

	// 3. No version constraint means installation is sufficient.
	if b.version == "" {
		return Result{
			Name:    b.name,
			Status:  Pass,
			Message: fmt.Sprintf("installed at %s", path),
		}
	}

	// 4. Detect the installed version, trying the right version flags.
	parsedVersion, err := detectVersion(ctx, path, b.name, b.versionArgs)
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Warn,
			Message: fmt.Sprintf("could not determine version: %v", err),
		}
	}

	// 5. Parse the extracted semantic version.
	ver, err := semver.NewVersion(parsedVersion)
	if err != nil {
		return Result{
			Name:    b.name,
			Status:  Warn,
			Message: fmt.Sprintf("could not parse version %q: %v", parsedVersion, err),
		}
	}

	// 6. Compare the installed version against the constraint.
	if constraint.Check(ver) {
		return Result{
			Name:    b.name,
			Status:  Pass,
			Message: fmt.Sprintf("%s (satisfies %s)", parsedVersion, b.version),
		}
	}

	return Result{
		Name:    b.name,
		Status:  Fail,
		Message: fmt.Sprintf("%s (wanted %s)", parsedVersion, b.version),
	}
}
