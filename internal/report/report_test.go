package report

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"

	"github.com/Inengs/vitals/internal/check"
)

func sampleResults() []check.Result {
	return []check.Result{
		{Name: "Go", Status: check.Pass, Message: "installed"},
		{Name: "Docker", Status: check.Warn, Message: "not running"},
		{Name: "Database", Status: check.Fail, Message: "unreachable"},
	}
}

func TestBuild(t *testing.T) {
	report := Build(sampleResults())

	if report.Summary.Total != 3 {
		t.Errorf("Total = %d, want 3", report.Summary.Total)
	}
	if report.Summary.Passed != 1 {
		t.Errorf("Passed = %d, want 1", report.Summary.Passed)
	}
	if report.Summary.Warned != 1 {
		t.Errorf("Warned = %d, want 1", report.Summary.Warned)
	}
	if report.Summary.Failed != 1 {
		t.Errorf("Failed = %d, want 1", report.Summary.Failed)
	}
}

func TestText(t *testing.T) {
	var buf bytes.Buffer

	err := Text(&buf, sampleResults())
	if err != nil {
		t.Fatalf("Text() error = %v", err)
	}

	output := buf.String()

	for _, expected := range []string{
		"Vitals Check",
		"[PASS] Go",
		"[WARN] Docker",
		"[FAIL] Database",
		"Passed: 1",
		"Warnings: 1",
		"Failed: 1",
	} {
		if !strings.Contains(output, expected) {
			t.Errorf("text output missing %q", expected)
		}
	}
}

func TestJSON(t *testing.T) {
	var buf bytes.Buffer

	err := JSON(&buf, sampleResults())
	if err != nil {
		t.Fatalf("JSON() error = %v", err)
	}

	var got Report
	if err := json.Unmarshal(buf.Bytes(), &got); err != nil {
		t.Fatalf("invalid JSON output: %v", err)
	}

	if got.Summary.Total != 3 {
		t.Errorf("Total = %d, want 3", got.Summary.Total)
	}

	if got.Results[0].Status != "pass" {
		t.Errorf("first status = %q, want pass", got.Results[0].Status)
	}
	if got.Version != SchemaVersion {
		t.Errorf("version = %d, want %d", got.Version, SchemaVersion)
	}
}

func TestBuildEmptyResults(t *testing.T) {
	report := Build(nil)

	if report.Summary.Total != 0 {
		t.Errorf("Total = %d, want 0", report.Summary.Total)
	}

	if len(report.Results) != 0 {
		t.Errorf("got %d results, want 0", len(report.Results))
	}
}
