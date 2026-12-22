package check

import (
	"context"
	"strings"
	"testing"
)

func TestEnvCheck(t *testing.T) {
	tests := []struct {
		name   string
		value  string
		status Status
	}{
		{"set_variable", "postgres://localhost", Pass},
		{"missing_variable", "", Warn},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv("VITALS_TEST_ENV", tt.value)

			c := &envCheck{name: "VITALS_TEST_ENV"}
			got := c.Run(context.Background())

			if got.Status != tt.status {
				t.Errorf("Status = %v, want %v", got.Status, tt.status)
			}
		})
	}
}

func TestEnvCheckMissingVariable(t *testing.T) {
	c := &envCheck{name: "VITALS_MISSING_ENV_VARIABLE"}
	got := c.Run(context.Background())

	if got.Status != Warn {
		t.Errorf("Status = %v, want Warn", got.Status)
	}
}

func TestEnvCheckMissingVariableHintWithoutSourceFile(t *testing.T) {
	c := &envCheck{name: "VITALS_MISSING_ENV_VARIABLE"}
	got := c.Run(context.Background())

	if strings.HasSuffix(got.FixHint, "in ") || strings.HasSuffix(got.FixHint, "in") {
		t.Errorf("FixHint ends with dangling 'in': %q", got.FixHint)
	}
	if !strings.Contains(got.FixHint, "VITALS_MISSING_ENV_VARIABLE") {
		t.Errorf("FixHint does not name the variable: %q", got.FixHint)
	}
}
