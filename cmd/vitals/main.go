package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"os"
	"os/signal"
	"path/filepath"
	"strings"
	"syscall"
	"time"

	"github.com/Inengs/vitals/internal/check"
	"github.com/Inengs/vitals/internal/config"
	fixpkg "github.com/Inengs/vitals/internal/fix"
	"github.com/Inengs/vitals/internal/initcmd"
	"github.com/Inengs/vitals/internal/report"
	"github.com/Inengs/vitals/internal/runner"

	// Register all available check types.
	_ "github.com/Inengs/vitals/internal/check"
)

const (
	exitOK      = 0
	exitFail    = 1
	exitWarning = 2
	exitError   = 3
)

// version is set at release time via -ldflags "-X main.version=...".
var version = "dev"

func main() {
	os.Exit(run())
}

func run() int {
	if len(os.Args) < 2 { // No command supplied.
		printUsage()     // Print usage information.
		return exitError // Exit with code 3 to indicate incorrect usage.
	}

	switch os.Args[1] {
	case "check":
		return runCheck(os.Args[2:]) // Run the "check" command with the remaining arguments.
	case "fix":
		return runFix(os.Args[2:])
	case "init":
		return runInit(os.Args[2:])

	case "list":
		return runList(os.Args[2:]) // Run the "list" command to display available check types.

	case "version", "--version", "-version":
		fmt.Printf("vitals %s\n", version)
		return 0

	case "help", "--help", "-h", "-help":
		printUsage() // Print usage information for the "help" command.
		return 0

	default:
		fmt.Fprintf(os.Stderr, "unknown command: %s\n\n", os.Args[1])
		printUsage()
		return exitError
	}
}

func runInit(args []string) int {
	flags := flag.NewFlagSet("init", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	force := flags.Bool("force", false, "replace an existing vitals.yaml")
	stdout := flags.Bool("stdout", false, "print YAML without writing a file")
	dir := flags.String("dir", ".", "project directory to scan")
	if code, done := parseFlags(flags, args); done {
		return code
	}
	entries, err := initcmd.Detect(os.DirFS(*dir))
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return exitError
	}
	data, err := initcmd.Render(entries)
	if err != nil {
		fmt.Fprintf(os.Stderr, "init: %v\n", err)
		return exitError
	}
	if *stdout {
		_, _ = os.Stdout.Write(data)
		if len(entries) == 0 {
			fmt.Fprintln(os.Stderr, "Nothing detected; printed a minimal template.")
		}
		return 0
	}
	target := filepath.Join(*dir, "vitals.yaml")
	if !*force {
		f, err := os.OpenFile(target, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0644)
		if err != nil {
			fmt.Fprintf(os.Stderr, "cannot create %s: %v\n", target, err)
			return exitError
		}
		if _, err = f.Write(data); err == nil {
			err = f.Close()
		} else {
			f.Close()
			os.Remove(target)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", target, err)
			return exitError
		}
	} else {
		f, err := os.CreateTemp(*dir, ".vitals-*.yaml")
		if err != nil {
			fmt.Fprintf(os.Stderr, "create temporary config: %v\n", err)
			return exitError
		}
		tmp := f.Name()
		defer os.Remove(tmp)
		if err = f.Chmod(0644); err == nil {
			_, err = f.Write(data)
		}
		if closeErr := f.Close(); err == nil {
			err = closeErr
		}
		if err == nil {
			err = os.Rename(tmp, target)
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "write %s: %v\n", target, err)
			return exitError
		}
	}
	if len(entries) == 0 {
		fmt.Fprintln(os.Stderr, "Nothing detected; created a minimal template.")
	}
	fmt.Printf("Created vitals.yaml with %d checks. Review it, then run: vitals check\n", len(entries))
	return 0
}

func runFix(args []string) int {
	flags := flag.NewFlagSet("fix", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)
	yes := flags.Bool("yes", false, "apply fixes without prompting")
	configPath := flags.String("config", "vitals.yaml", "configuration file")
	only := flags.String("only", "", "run only selected check types")
	allowExec := flags.Bool("allow-exec", false, "allow command checks to run shell code from the config file (trusted repositories only)")
	if code, done := parseFlags(flags, args); done {
		return code
	}
	if *only != "" {
		if err := validateOnlyFilter(*only); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitError
		}
	}
	if os.Getenv("CI") != "" && !*yes {
		fmt.Fprintln(os.Stderr, "refusing to prompt in CI; pass --yes to apply fixes")
		return exitError
	}
	if !*yes {
		if info, err := os.Stdin.Stat(); err != nil || info.Mode()&os.ModeCharDevice == 0 {
			fmt.Fprintln(os.Stderr, "refusing to prompt without interactive stdin; pass --yes to apply fixes")
			return exitError
		}
	}
	cfgPath := resolveConfigPath(flags, *configPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		reportConfigError(cfgPath, err)
		return exitError
	}
	configured, err := cfg.BuildChecks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "check configuration error: %v\n", err)
		return exitError
	}
	if *only != "" {
		configured = filterChecks(configured, *only)
		if len(configured) == 0 {
			fmt.Fprintln(os.Stderr, "no checks matched the supplied filter")
			return exitError
		}
	}
	ctx, stop := signalContext()
	defer stop()
	ctx = check.WithExecAllowed(ctx, *allowExec)
	run := func() []check.Result { return runner.Run(ctx, configured, 4, 5*time.Second) }
	results := run()
	fixErr := fixpkg.Apply(ctx, configured, results, *yes)
	if fixErr != nil {
		fmt.Fprintf(os.Stderr, "fix error: %v\n", fixErr)
	}
	results = run()
	if err := report.Text(os.Stdout, results); err != nil {
		fmt.Fprintf(os.Stderr, "report error: %v\n", err)
		return exitError
	}
	if fixErr != nil {
		return exitError
	}
	return resultExitCode(results)
}

func runCheck(args []string) int {
	flags := flag.NewFlagSet("check", flag.ContinueOnError)
	flags.SetOutput(os.Stderr)

	jsonOutput := flags.Bool("json", false, "output results as JSON")
	only := flags.String("only", "", "run only selected check types")
	configPath := flags.String("config", "vitals.yaml", "configuration file")
	allowExec := flags.Bool("allow-exec", false, "allow command checks to run shell code from the config file (trusted repositories only)")

	if code, done := parseFlags(flags, args); done {
		return code
	}
	if *only != "" {
		if err := validateOnlyFilter(*only); err != nil {
			fmt.Fprintln(os.Stderr, err)
			return exitError
		}
	}

	// Load configuration.
	cfgPath := resolveConfigPath(flags, *configPath)
	cfg, err := config.Load(cfgPath)
	if err != nil {
		reportConfigError(cfgPath, err)
		return exitError
	}

	// Build configured checks.
	configured, err := cfg.BuildChecks()
	if err != nil {
		fmt.Fprintf(os.Stderr, "check configuration error: %v\n", err)
		return exitError
	}

	// Filter checks if --only was supplied.
	if *only != "" {
		configured = filterChecks(configured, *only)

		if len(configured) == 0 {
			fmt.Fprintln(os.Stderr, "no checks matched the supplied filter")
			return exitError
		}
	}

	// Execute checks.
	ctx, stop := signalContext()
	defer stop()
	ctx = check.WithExecAllowed(ctx, *allowExec)

	results := runner.Run(
		ctx,
		configured,
		4,
		5*time.Second,
	)

	// Generate report.
	var reportErr error

	if *jsonOutput {
		reportErr = report.JSON(os.Stdout, results)
	} else {
		reportErr = report.Text(os.Stdout, results)
	}

	if reportErr != nil {
		fmt.Fprintf(os.Stderr, "report error: %v\n", reportErr)
		return exitError
	}

	return resultExitCode(results)
}

func resultExitCode(results []check.Result) int {
	warned := false
	for _, result := range results {
		if result.Status == check.Fail {
			return exitFail
		}
		if result.Status == check.Warn {
			warned = true
		}
	}
	if warned {
		return exitWarning
	}
	return exitOK
}

// filterChecks returns only checks whose type matches the supplied list.
func filterChecks(
	configured []config.ConfiguredCheck,
	filter string,
) []config.ConfiguredCheck {
	types := strings.Split(filter, ",")

	selected := make(map[string]bool)

	for _, t := range types {
		selected[strings.TrimSpace(t)] = true
	}

	filtered := make([]config.ConfiguredCheck, 0)

	for _, item := range configured {
		checkType, _ := item.Config["type"].(string)

		if selected[checkType] {
			filtered = append(filtered, item)
		}
	}

	return filtered
}

func runList(args []string) int {
	if len(args) > 0 {
		fmt.Fprintf(os.Stderr, "list takes no arguments: %s\n", strings.Join(args, " "))
		return exitError
	}
	fmt.Println("Available check types:")
	fmt.Println(check.Names())
	return 0
}

// parseFlags parses a subcommand flag set. done=true means the caller
// should return code immediately: 0 for --help, exitError for a parse
// failure or unexpected positional arguments.
func parseFlags(flags *flag.FlagSet, args []string) (code int, done bool) {
	if err := flags.Parse(args); err != nil {
		if errors.Is(err, flag.ErrHelp) {
			return 0, true
		}
		return exitError, true
	}
	if flags.NArg() > 0 {
		fmt.Fprintf(os.Stderr, "unexpected argument(s): %s\n", strings.Join(flags.Args(), " "))
		return exitError, true
	}
	return 0, false
}

// findConfigUpwards searches start and each parent directory for a
// vitals.yaml. It returns the config path and the directory containing it.
func findConfigUpwards(start string) (path string, dir string, ok bool) {
	abs, err := filepath.Abs(start)
	if err != nil {
		return "", "", false
	}
	for {
		candidate := filepath.Join(abs, "vitals.yaml")
		if info, err := os.Stat(candidate); err == nil && !info.IsDir() {
			return candidate, abs, true
		}
		parent := filepath.Dir(abs)
		if parent == abs {
			return "", "", false
		}
		abs = parent
	}
}

// resolveConfigPath returns the config file to load. An explicit --config
// is used as-is. Otherwise vitals.yaml is searched upward from the current
// directory; when found in a parent directory the process switches to that
// directory so relative paths in checks resolve against the project root.
func resolveConfigPath(flags *flag.FlagSet, configured string) string {
	explicit := false
	flags.Visit(func(f *flag.Flag) {
		if f.Name == "config" {
			explicit = true
		}
	})
	if explicit {
		return configured
	}
	if path, dir, found := findConfigUpwards("."); found {
		_ = os.Chdir(dir)
		return path
	}
	return configured
}

// validateOnlyFilter rejects --only values naming unregistered check types,
// instead of silently ignoring the typo.
func validateOnlyFilter(filter string) error {
	known := make(map[string]bool)
	for _, name := range check.NamesList() {
		known[name] = true
	}

	var unknown []string
	supplied := 0
	for _, t := range strings.Split(filter, ",") {
		t = strings.TrimSpace(t)
		if t == "" {
			continue
		}
		supplied++
		if !known[t] {
			unknown = append(unknown, t)
		}
	}
	if supplied == 0 {
		return fmt.Errorf("--only: no check types supplied")
	}
	if len(unknown) > 0 {
		return fmt.Errorf("unknown check type(s) in --only: %s (available: %s)", strings.Join(unknown, ", "), check.Names())
	}
	return nil
}

// signalContext returns a context cancelled on SIGINT/SIGTERM, so Ctrl-C
// stops checks promptly instead of waiting for per-check timeouts.
func signalContext() (context.Context, context.CancelFunc) {
	return signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
}

// reportConfigError prints a friendly message when the config file is
// missing, and the raw error for anything else (bad YAML, missing type...).
func reportConfigError(path string, err error) {
	if errors.Is(err, fs.ErrNotExist) {
		if path == "vitals.yaml" {
			fmt.Fprintln(os.Stderr, "No vitals.yaml found in this directory.")
			fmt.Fprintln(os.Stderr, "Run `vitals init` to generate one from your project, then `vitals check`.")
		} else {
			fmt.Fprintf(os.Stderr, "Config file %s not found.\n", path)
		}
		return
	}

	fmt.Fprintf(os.Stderr, "configuration error: %v\n", err)
}

func printUsage() {
	fmt.Println(`Vitals - Project Environment Checker

Usage:
  vitals <command> [options]

Commands:
  check       Run project environment checks
  list        List available check types
  init        Generate a starter vitals.yaml
  fix         Apply available fixes and re-check
  version     Show vitals version
  help        Show this help message

Check options:
  --json              Output results as JSON
  --only               Run selected check types
  --config             Specify configuration file
  --allow-exec         Let "command" checks run shell code from the config. Off by default: only use it on repositories you trust.

Examples:
  vitals check
  vitals check --json
  vitals check --only binary,port_free
  vitals check --config ./vitals.yaml
  vitals check --allow-exec
  vitals --version
  vitals list`)
	fmt.Println(`Exit codes:
  0  All checks passed without warnings
  1  One or more checks failed (takes priority over warnings)
  2  Checks completed with warnings and no failures
  3  Usage, configuration, or internal error`)
}
