package check

import (
	"context"
	"strings"
	"testing"
)

func TestStatusString(t *testing.T) {
	tests := []struct {
		status Status
		want   string
	}{
		{Pass, "pass"},
		{Warn, "warn"},
		{Fail, "fail"},
		{Status(99), "unknown"},
	}

	for _, tt := range tests {
		if got := tt.status.String(); got != tt.want {
			t.Errorf("Status(%d).String() = %q, want %q",
				tt.status, got, tt.want)
		}
	}
}

func TestRegisterAndBuild(t *testing.T) {
	const name = "test_check"

	Register(name, func(cfg map[string]any) (Check, error) {
		return &testCheck{}, nil
	})

	_, err := Build(name, nil)
	if err != nil {
		t.Fatalf("Build() error = %v", err)
	}
}

func TestValidateFields(t *testing.T) {
	err := ValidateFields("binary", map[string]any{"name": "go", "bogus": 1})
	if err == nil || !strings.Contains(err.Error(), "bogus") {
		t.Errorf("ValidateFields(binary, bogus) = %v, want unknown-field error", err)
	}

	if err := ValidateFields("binary", map[string]any{"name": "go", "version": ">=1.22"}); err != nil {
		t.Errorf("ValidateFields(binary, known fields) = %v, want nil", err)
	}

	// Types registered without a field list stay permissive.
	Register("fields_test", func(map[string]any) (Check, error) { return &testCheck{}, nil })
	if err := ValidateFields("fields_test", map[string]any{"anything": 1}); err != nil {
		t.Errorf("ValidateFields(fields_test) = %v, want nil", err)
	}
}

func TestBuildUnknownCheck(t *testing.T) {
	_, err := Build("does_not_exist", nil)
	if err == nil {
		t.Fatal("Build() expected an error for unknown check")
	}
	if !strings.Contains(err.Error(), "unknown check type") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestNamesSorted(t *testing.T) {
	Register("z_test", func(map[string]any) (Check, error) {
		return &testCheck{}, nil
	})
	Register("a_test", func(map[string]any) (Check, error) {
		return &testCheck{}, nil
	})

	names := Names()
	if !strings.Contains(names, "a_test") ||
		!strings.Contains(names, "z_test") {
		t.Errorf("Names() missing registered checks: %s", names)
	}

	if strings.Index(names, "a_test") > strings.Index(names, "z_test") {
		t.Errorf("Names() is not sorted: %s", names)
	}
}

type testCheck struct{}

func (*testCheck) Run(context.Context) Result {
	return Result{Status: Pass}
}
