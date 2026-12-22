package config

import (
	"strings"
	"testing"

	_ "github.com/Inengs/vitals/internal/check"
)

func TestBuildChecks(t *testing.T) {
	input := []byte(`
checks:
  - type: binary
    name: go
  - type: port_free
    port: 5432
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatal(err)
	}

	configured, err := cfg.BuildChecks()
	if err != nil {
		t.Fatalf("BuildChecks() error = %v", err)
	}

	if len(configured) != 2 {
		t.Fatalf("got %d configured checks, want 2", len(configured))
	}

	for i, item := range configured {
		if item.Check == nil {
			t.Errorf("configured check %d is nil", i)
		}
	}
}

func TestBuildChecksUnknownType(t *testing.T) {
	input := []byte(`
checks:
  - type: unknown_check
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatal(err)
	}

	_, err = cfg.BuildChecks()
	if err == nil {
		t.Error("expected error for unknown check type")
	}
}

func TestBuildChecksUnknownField(t *testing.T) {
	input := []byte(`
checks:
  - type: binary
    name: go
    bogus_field: true
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatal(err)
	}

	_, err = cfg.BuildChecks()
	if err == nil {
		t.Fatal("expected error for unknown field")
	}
	if !strings.Contains(err.Error(), "bogus_field") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestBuildChecksCommonFields(t *testing.T) {
	valid := []byte(`
checks:
  - type: binary
    name: go
    label: Go toolchain
    required: false
    timeout: 10s
`)

	cfg, err := ParseBytes(valid)
	if err != nil {
		t.Fatal(err)
	}
	if _, err := cfg.BuildChecks(); err != nil {
		t.Fatalf("common fields rejected: %v", err)
	}

	for field, value := range map[string]string{
		"label":    "42",
		"required": "\"yes\"",
		"timeout":  "\"eventually\"",
	} {
		input := []byte("checks:\n  - type: binary\n    name: go\n    " + field + ": " + value + "\n")
		cfg, err := ParseBytes(input)
		if err != nil {
			t.Fatalf("%s: ParseBytes: %v", field, err)
		}
		if _, err := cfg.BuildChecks(); err == nil {
			t.Errorf("%s: %s accepted, want type error", field, value)
		}
	}
}
