package check

import (
	"context"
	"testing"
)

func TestBinaryCheckInstalled(t *testing.T) {
	c := &binaryCheck{name: "go"}
	got := c.Run(context.Background())

	if got.Status != Pass {
		t.Errorf("expected Go binary to pass, got %v: %s",
			got.Status, got.Message)
	}
}

func TestBinaryCheckMissing(t *testing.T) {
	c := &binaryCheck{name: "vitals_binary_that_does_not_exist"}
	got := c.Run(context.Background())

	if got.Status != Fail {
		t.Errorf("expected Fail, got %v", got.Status)
	}
}

func TestBinaryCheckInvalidVersionConstraint(t *testing.T) {
	_, err := Build("binary", map[string]any{
		"name":    "go",
		"version": "not-a-valid-constraint",
	})

	if err == nil {
		t.Error("expected invalid version constraint error")
	}
}

func TestBinaryCheckNonStringVersionRejected(t *testing.T) {
	// `version: 1.21` unquoted parses as a float; it must not silently
	// degrade to a presence-only check.
	_, err := Build("binary", map[string]any{
		"name":    "go",
		"version": 1.21,
	})

	if err == nil {
		t.Error("expected error for non-string version")
	}
}

func TestBinaryCheckInvalidVersionArgsRejected(t *testing.T) {
	for _, args := range []any{"--version", []any{42}} {
		_, err := Build("binary", map[string]any{
			"name":         "go",
			"version_args": args,
		})
		if err == nil {
			t.Errorf("version_args %v: expected error", args)
		}
	}
}
