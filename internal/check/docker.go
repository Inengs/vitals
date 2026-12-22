package check

import (
	"context"
	"fmt"
	"os/exec"

	"github.com/Masterminds/semver/v3"
)

// dockerCheck verifies that Docker is installed and its daemon is running.
type dockerCheck struct {
	version    string
	constraint *semver.Constraints
}

func init() {
	RegisterWithFields("docker_running", []string{"version"}, func(cfg map[string]any) (Check, error) {
		version, err := strField(cfg, "version")
		if err != nil {
			return nil, fmt.Errorf("docker_running: %w", err)
		}
		if version == "" {
			return &dockerCheck{}, nil
		}
		constraint, err := semver.NewConstraint(version)
		if err != nil {
			return nil, fmt.Errorf("docker_running: invalid version constraint %q: %w", version, err)
		}
		return &dockerCheck{version: version, constraint: constraint}, nil
	})
}

func (d *dockerCheck) Run(ctx context.Context) Result {
	// Check whether Docker is installed.
	path, err := exec.LookPath("docker")
	if err != nil {
		return Result{
			Name:    "docker_running",
			Status:  Fail,
			Message: "Docker is not installed or is not available on PATH",
		}
	}

	// Check whether the Docker daemon is running. Asking only for the server
	// version keeps the output short; `docker info` also prints every plugin.
	cmd := exec.CommandContext(ctx, path, "version", "--format", "{{.Server.Version}}")
	out, err := cmd.CombinedOutput()

	if err != nil {
		return Result{
			Name:   "docker_running",
			Status: Fail,
			Message: fmt.Sprintf(
				"Docker is installed but the daemon is not accessible: %s",
				summarize(string(out), 160),
			),
		}
	}

	return dockerVersionResult(summarize(string(out), 64), d.version, d.constraint)
}

// dockerVersionResult evaluates the reported server version against the
// optional constraint. It is split out so tests need no Docker daemon.
func dockerVersionResult(serverVersion, want string, constraint *semver.Constraints) Result {
	if constraint == nil {
		return Result{
			Name:    "docker_running",
			Status:  Pass,
			Message: fmt.Sprintf("Docker daemon is running (server %s)", serverVersion),
		}
	}

	extracted, err := extractVersion(serverVersion)
	if err != nil {
		return Result{
			Name:    "docker_running",
			Status:  Warn,
			Message: fmt.Sprintf("could not parse Docker server version %q", serverVersion),
		}
	}
	ver, err := semver.NewVersion(extracted)
	if err != nil {
		return Result{
			Name:    "docker_running",
			Status:  Warn,
			Message: fmt.Sprintf("could not parse Docker server version %q: %v", serverVersion, err),
		}
	}

	if constraint.Check(ver) {
		return Result{
			Name:    "docker_running",
			Status:  Pass,
			Message: fmt.Sprintf("Docker daemon is running (server %s, satisfies %s)", serverVersion, want),
		}
	}
	return Result{
		Name:    "docker_running",
		Status:  Fail,
		Message: fmt.Sprintf("Docker daemon is running (server %s, wanted %s)", serverVersion, want),
	}
}
