// Package check defines the Check interface and the registry of check types.
//
// Each check type (binary, port_free, env_var, etc.) lives in its own file
// and calls Register in init(), so adding a check type means adding one file.
package check

import (
	"context"
	"fmt"
	"sort"
	"strings"
	"sync"
	"time"
)

// Status of a check result
type Status int

const (
	Pass Status = iota
	Warn
	Fail
)

// String returns the lowercase status name used in JSON reports:
// "pass", "warn", or "fail".
func (s Status) String() string {
	switch s {
	case Pass:
		return "pass"
	case Warn:
		return "warn"
	case Fail:
		return "fail"
	}
	return "unknown"
}

// Result is the outcome of running a check.
type Result struct {
	Name    string
	Status  Status
	Message string
	FixHint string
	Fixable bool
}

// Check is the interface every check type must implement.
type Check interface {
	Run(ctx context.Context) Result
}

// Fixer is implemented by checks that can auto-fix their own failures.
type Fixer interface {
	Fix(ctx context.Context) error
}

// Factory builds a Check from a generic config map (parsed from vitals.yaml).
type Factory func(cfg map[string]any) (Check, error)

var (
	registryMu     sync.RWMutex
	registry       = map[string]Factory{}
	registryFields = map[string]map[string]bool{}
)

// Register a check type. Typically called from init() in each check file.
func Register(name string, f Factory) {
	registryMu.Lock()
	defer registryMu.Unlock()
	registry[name] = f
}

// RegisterWithFields is Register plus the config fields the factory accepts,
// so BuildChecks can reject unknown fields (usually typos) instead of
// silently ignoring them.
func RegisterWithFields(name string, fields []string, f Factory) {
	Register(name, f)

	allowed := make(map[string]bool, len(fields))
	for _, field := range fields {
		allowed[field] = true
	}

	registryMu.Lock()
	defer registryMu.Unlock()
	registryFields[name] = allowed
}

// commonFields are accepted on every check, regardless of type.
var commonFields = map[string]bool{
	"label":    true,
	"required": true,
	"timeout":  true,
}

// ValidateFields reports config keys the named check does not accept. Types
// registered with plain Register carry no field list and stay permissive.
func ValidateFields(name string, cfg map[string]any) error {
	registryMu.RLock()
	allowed, ok := registryFields[name]
	registryMu.RUnlock()
	if !ok {
		return nil
	}

	var unknown []string
	for key := range cfg {
		if !allowed[key] && !commonFields[key] {
			unknown = append(unknown, key)
		}
	}
	if len(unknown) > 0 {
		sort.Strings(unknown)
		return fmt.Errorf("unknown field(s): %s", strings.Join(unknown, ", "))
	}
	return nil
}

// ValidateCommonFields checks the types of the shared label/required/
// timeout fields, when present.
func ValidateCommonFields(cfg map[string]any) error {
	if value, ok := cfg["label"]; ok && value != nil {
		if _, ok := value.(string); !ok {
			return fmt.Errorf("label must be a string")
		}
	}
	if value, ok := cfg["required"]; ok && value != nil {
		if _, ok := value.(bool); !ok {
			return fmt.Errorf("required must be a boolean")
		}
	}
	if value, ok := cfg["timeout"]; ok && value != nil {
		if _, err := parseTimeoutValue(value); err != nil {
			return err
		}
	}
	return nil
}

// CommonLabel returns the display-name override configured with `label`, or
// "" when absent. Assumes ValidateCommonFields has passed.
func CommonLabel(cfg map[string]any) string {
	label, _ := cfg["label"].(string)
	return label
}

// CommonRequired reports whether a failed check should fail the run. It
// defaults to true; `required: false` downgrades failures to warnings.
func CommonRequired(cfg map[string]any) bool {
	required, _ := cfg["required"].(bool)
	raw, present := cfg["required"]
	if !present || raw == nil {
		return true
	}
	return required
}

// CommonTimeout returns the per-check timeout configured with `timeout`,
// and whether one was configured (and valid).
func CommonTimeout(cfg map[string]any) (time.Duration, bool) {
	value, ok := cfg["timeout"]
	if !ok || value == nil {
		return 0, false
	}
	d, err := parseTimeoutValue(value)
	if err != nil {
		return 0, false
	}
	return d, true
}

// parseTimeoutValue accepts a duration string ("500ms", "10s") or a number
// of seconds.
func parseTimeoutValue(value any) (time.Duration, error) {
	var d time.Duration
	switch v := value.(type) {
	case string:
		parsed, err := time.ParseDuration(strings.TrimSpace(v))
		if err != nil {
			return 0, fmt.Errorf("invalid timeout %q: %w", v, err)
		}
		d = parsed
	case int:
		d = time.Duration(v) * time.Second
	case int64:
		d = time.Duration(v) * time.Second
	case uint64:
		d = time.Duration(v) * time.Second
	case float64:
		d = time.Duration(v * float64(time.Second))
	default:
		return 0, fmt.Errorf("timeout must be a duration string such as \"10s\" or a number of seconds")
	}
	if d <= 0 {
		return 0, fmt.Errorf("timeout must be positive, got %v", d)
	}
	return d, nil
}

// strField returns cfg[key] as a string: "" when absent, an error when the
// value is present but not a string (e.g. `version: 1.21` parses as a float).
func strField(cfg map[string]any, key string) (string, error) {
	value, ok := cfg[key]
	if !ok || value == nil {
		return "", nil
	}
	s, ok := value.(string)
	if !ok {
		return "", fmt.Errorf("%s must be a string", key)
	}
	return s, nil
}

// portField extracts and range-checks the shared `port` config field.
func portField(cfg map[string]any, typeName string) (int, error) {
	portValue, ok := cfg["port"]
	if !ok {
		return 0, fmt.Errorf("%s: missing %q", typeName, "port")
	}

	var port int
	switch v := portValue.(type) {
	case int:
		port = v
	case int64:
		port = int(v)
	case uint64:
		port = int(v)
	case float64:
		if v != float64(int(v)) {
			return 0, fmt.Errorf("%s: port must be an integer", typeName)
		}
		port = int(v)
	default:
		return 0, fmt.Errorf("%s: port must be a number", typeName)
	}

	if port < 1 || port > 65535 {
		return 0, fmt.Errorf("%s: invalid port %d", typeName, port)
	}
	return port, nil
}

// Build constructs a check by type name.
func Build(name string, cfg map[string]any) (Check, error) {
	registryMu.RLock()
	f, ok := registry[name]
	registryMu.RUnlock()
	if !ok {
		return nil, fmt.Errorf("unknown check type: %q (available: %s)", name, Names())
	}
	return f(cfg)
}

// Names returns all registered check type names, sorted and comma-separated.
func Names() string {
	return strings.Join(NamesList(), ", ")
}

// NamesList returns all registered check type names, sorted.
func NamesList() []string {
	registryMu.RLock()
	defer registryMu.RUnlock()

	names := make([]string, 0, len(registry))

	for n := range registry {
		names = append(names, n)
	}

	sort.Strings(names)

	return names
}
