package main

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Inengs/vitals/internal/check"
)

func TestResultExitCode(t *testing.T) {
	tests := []struct {
		name    string
		results []check.Result
		want    int
	}{
		{"pass", []check.Result{{Status: check.Pass}}, exitOK},
		{"warnings", []check.Result{{Status: check.Warn}}, exitWarning},
		{"failures", []check.Result{{Status: check.Fail}}, exitFail},
		{"failure takes priority", []check.Result{{Status: check.Warn}, {Status: check.Fail}}, exitFail},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := resultExitCode(tt.results); got != tt.want {
				t.Fatalf("got %d, want %d", got, tt.want)
			}
		})
	}
}

func TestCLIUsageAndConfigErrors(t *testing.T) {
	if got := run(); got != exitError {
		t.Fatalf("missing command: got %d", got)
	}
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	os.Args = []string{"vitals", "nonesuch"}
	if got := run(); got != exitError {
		t.Fatalf("unknown command: got %d", got)
	}
	if got := runCheck([]string{"--unknown"}); got != exitError {
		t.Fatalf("invalid flag: got %d", got)
	}
	if got := runCheck([]string{"--config", filepath.Join(t.TempDir(), "missing.yaml")}); got != exitError {
		t.Fatalf("missing config: got %d", got)
	}
	bad := filepath.Join(t.TempDir(), "vitals.yaml")
	if err := os.WriteFile(bad, []byte("checks: ["), 0600); err != nil {
		t.Fatal(err)
	}
	if got := runCheck([]string{"--config", bad}); got != exitError {
		t.Fatalf("invalid config: got %d", got)
	}
}

func TestCLIHelpExitsZero(t *testing.T) {
	for name, runSub := range map[string]func([]string) int{
		"check": runCheck,
		"fix":   runFix,
		"init":  runInit,
	} {
		if got := runSub([]string{"--help"}); got != 0 {
			t.Errorf("%s --help: got %d, want 0", name, got)
		}
	}
}

func TestCLIPositionalArgsRejected(t *testing.T) {
	if got := runCheck([]string{"bogus"}); got != exitError {
		t.Errorf("check bogus: got %d, want %d", got, exitError)
	}
	if got := runFix([]string{"bogus"}); got != exitError {
		t.Errorf("fix bogus: got %d, want %d", got, exitError)
	}
	if got := runInit([]string{"bogus"}); got != exitError {
		t.Errorf("init bogus: got %d, want %d", got, exitError)
	}
	if got := runList([]string{"bogus"}); got != exitError {
		t.Errorf("list bogus: got %d, want %d", got, exitError)
	}
}

func TestCLIOnlyFilterValidation(t *testing.T) {
	if got := runCheck([]string{"--only", "bogus"}); got != exitError {
		t.Errorf("--only bogus: got %d, want %d", got, exitError)
	}
	if got := runCheck([]string{"--only", "binary,bogus"}); got != exitError {
		t.Errorf("--only binary,bogus: got %d, want %d", got, exitError)
	}
	if err := validateOnlyFilter("binary, port_free"); err != nil {
		t.Errorf("valid filter rejected: %v", err)
	}
	if err := validateOnlyFilter(","); err == nil {
		t.Error("empty filter entries accepted")
	}
}

func TestFindConfigUpwards(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "a", "b")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "vitals.yaml"), []byte("checks:\n  - type: binary\n    name: go\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	path, dir, ok := findConfigUpwards(sub)
	if !ok {
		t.Fatal("expected to find parent vitals.yaml")
	}
	if dir != root {
		t.Errorf("dir = %q, want %q", dir, root)
	}
	if filepath.Base(path) != "vitals.yaml" {
		t.Errorf("path = %q, want .../vitals.yaml", path)
	}

	if _, _, ok := findConfigUpwards(t.TempDir()); ok {
		// A sibling temp dir may still find one if the machine has a
		// stray vitals.yaml at a common ancestor; only fail when the
		// search itself is broken. Skip strictness here.
		t.Skip("stray vitals.yaml above temp dir")
	}
}

func TestCheckDiscoversConfigFromSubdirectory(t *testing.T) {
	root := t.TempDir()
	sub := filepath.Join(root, "sub")
	if err := os.MkdirAll(sub, 0o755); err != nil {
		t.Fatal(err)
	}
	config := "checks:\n  - type: file_exists\n    path: marker.txt\n"
	if err := os.WriteFile(filepath.Join(root, "vitals.yaml"), []byte(config), 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(filepath.Join(root, "marker.txt"), []byte("x"), 0o644); err != nil {
		t.Fatal(err)
	}

	t.Chdir(sub)
	if got := runCheck(nil); got != exitOK {
		t.Errorf("runCheck from subdir: got %d, want %d (config discovery + relative paths resolve at project root)", got, exitOK)
	}
}

func TestCLIVersion(t *testing.T) {
	oldArgs := os.Args
	t.Cleanup(func() { os.Args = oldArgs })
	for _, arg := range []string{"--version", "version"} {
		os.Args = []string{"vitals", arg}
		if got := run(); got != 0 {
			t.Errorf("%s: got %d, want 0", arg, got)
		}
	}
}
