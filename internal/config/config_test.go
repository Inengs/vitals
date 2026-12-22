package config

import (
	"strings"
	"testing"
)

func TestParseBytes(t *testing.T) {
	input := []byte(`
checks:
  - type: binary
    name: go
  - type: port_free
    port: 5432
`)

	cfg, err := ParseBytes(input)
	if err != nil {
		t.Fatalf("ParseBytes() error = %v", err)
	}

	if len(cfg.Checks) != 2 {
		t.Fatalf("got %d checks, want 2", len(cfg.Checks))
	}

	if cfg.Checks[0]["type"] != "binary" {
		t.Errorf("first check type = %v, want binary", cfg.Checks[0]["type"])
	}
}

func TestParseBytesMissingType(t *testing.T) {
	input := []byte(`
checks:
  - name: go
`)

	_, err := ParseBytes(input)
	if err == nil {
		t.Fatal("expected validation error")
	}

	if !strings.Contains(err.Error(), "type") {
		t.Errorf("unexpected error: %v", err)
	}
}

func TestParseBytesInvalidYAML(t *testing.T) {
	input := []byte(`checks: [invalid`)

	_, err := ParseBytes(input)
	if err == nil {
		t.Error("expected YAML parsing error")
	}
}

func TestParseBytesEmptyChecks(t *testing.T) {
	for _, input := range []string{"checks: []\n", "{}\n", ""} {
		if _, err := ParseBytes([]byte(input)); err == nil {
			t.Errorf("input %q: expected error for missing/empty checks", input)
		}
	}
}

func TestParseBytesUnknownTopLevelField(t *testing.T) {
	input := []byte("checks:\n  - type: binary\n    name: go\nbogus_top: true\n")
	if _, err := ParseBytes(input); err == nil {
		t.Fatal("expected error for unknown top-level field")
	}
}

func TestLoadMissingFile(t *testing.T) {
	_, err := Load("file_that_does_not_exist.yaml")
	if err == nil {
		t.Error("expected file read error")
	}
}
