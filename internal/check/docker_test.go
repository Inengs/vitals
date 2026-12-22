package check

import (
	"context"
	"os/exec"
	"testing"

	"github.com/Masterminds/semver/v3"
)

func TestDockerCheck(t *testing.T) {
	if _, err := exec.LookPath("docker"); err != nil {
		t.Skip("Docker is not installed; skipping integration test")
	}

	c := &dockerCheck{}
	got := c.Run(context.Background())

	if got.Name != "docker_running" {
		t.Errorf("Name = %q, want docker_running", got.Name)
	}

	if got.Status != Pass && got.Status != Fail {
		t.Errorf("unexpected status: %v", got.Status)
	}
}

func TestDockerVersionResult(t *testing.T) {
	constraint := func(s string) *semver.Constraints {
		c, err := semver.NewConstraint(s)
		if err != nil {
			t.Fatal(err)
		}
		return c
	}

	tests := []struct {
		name    string
		version string
		want    string
		c       *semver.Constraints
		status  Status
	}{
		{"no constraint", "24.0.3", "", nil, Pass},
		{"satisfies", "24.0.3", ">=24", constraint(">=24"), Pass},
		{"too old", "24.0.3", ">=25", constraint(">=25"), Fail},
		{"unparseable warns", "not-a-version", ">=24", constraint(">=24"), Warn},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := dockerVersionResult(tt.version, tt.want, tt.c)
			if got.Status != tt.status {
				t.Errorf("Status = %v (%s), want %v", got.Status, got.Message, tt.status)
			}
		})
	}
}

func TestDockerCheckFactoryVersion(t *testing.T) {
	if _, err := Build("docker_running", map[string]any{"version": "not-a-constraint("}); err == nil {
		t.Error("expected error for invalid version constraint")
	}
	if _, err := Build("docker_running", map[string]any{"version": 24}); err == nil {
		t.Error("expected error for non-string version")
	}
	if _, err := Build("docker_running", map[string]any{"version": ">=24"}); err != nil {
		t.Errorf("valid constraint rejected: %v", err)
	}
}
