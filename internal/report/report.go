package report

import (
	"encoding/json"
	"fmt"
	"io"
	"strings"

	"github.com/Inengs/vitals/internal/check"
)

// Summary contains the overall outcome of all checks.
type Summary struct {
	Total  int `json:"total"`
	Passed int `json:"passed"`
	Warned int `json:"warned"`
	Failed int `json:"failed"`
}

// SchemaVersion is the JSON report format version. Bump it on any
// incompatible change to the JSON contract (field names or values).
const SchemaVersion = 1

// Report represents the complete check report.
type Report struct {
	Version int           `json:"version"`
	Summary Summary       `json:"summary"`
	Results []ResultEntry `json:"results"`
}

// ResultEntry represents one check result in the report.
type ResultEntry struct {
	Name    string `json:"name"`
	Status  string `json:"status"`
	Message string `json:"message"`
	FixHint string `json:"fix_hint,omitempty"`
	Fixable bool   `json:"fixable"`
}

// Build creates a report from the results returned by the runner.
func Build(results []check.Result) Report {
	report := Report{
		Version: SchemaVersion,
		Summary: Summary{
			Total: len(results),
		},
		Results: make([]ResultEntry, 0, len(results)),
	}

	for _, result := range results {
		switch result.Status {
		case check.Pass:
			report.Summary.Passed++
		case check.Warn:
			report.Summary.Warned++
		case check.Fail:
			report.Summary.Failed++
		}

		report.Results = append(report.Results, ResultEntry{
			Name:    result.Name,
			Status:  result.Status.String(),
			Message: result.Message,
			FixHint: result.FixHint,
			Fixable: result.Fixable,
		})
	}

	return report
}

// Text writes a human-readable report to the supplied writer.
func Text(w io.Writer, results []check.Result) error {
	report := Build(results)

	var output strings.Builder

	fmt.Fprintln(&output, "\nVitals Check")
	fmt.Fprintln(&output, strings.Repeat("-", 40))

	for _, result := range report.Results {
		fmt.Fprintf(
			&output,
			"[%s] %s: %s\n",
			strings.ToUpper(result.Status),
			result.Name,
			result.Message,
		)

		if result.FixHint != "" {
			fmt.Fprintf(&output, "  Fix: %s\n", result.FixHint)
		}
	}

	fmt.Fprintln(&output, strings.Repeat("-", 40))

	fmt.Fprintf(
		&output,
		"Total: %d | Passed: %d | Warnings: %d | Failed: %d\n",
		report.Summary.Total,
		report.Summary.Passed,
		report.Summary.Warned,
		report.Summary.Failed,
	)

	_, err := io.WriteString(w, output.String())
	return err
}

// JSON writes the report as formatted JSON.
func JSON(w io.Writer, results []check.Result) error {
	report := Build(results)

	encoder := json.NewEncoder(w)
	encoder.SetIndent("", "  ")

	return encoder.Encode(report)
}
