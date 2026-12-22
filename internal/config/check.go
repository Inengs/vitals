package config

import (
	"fmt"

	"github.com/Inengs/vitals/internal/check"
)

// ConfiguredCheck connects a YAML configuration to its check implementation.
type ConfiguredCheck struct {
	Config map[string]any
	Check  check.Check
}

// BuildChecks constructs all checks defined in the configuration.
func (c *Config) BuildChecks() ([]ConfiguredCheck, error) {
	configured := make([]ConfiguredCheck, 0, len(c.Checks))

	for i, cfg := range c.Checks {
		name, _ := cfg["type"].(string)

		// Remove the type field before passing the remaining config
		// to the check factory.
		checkConfig := make(map[string]any, len(cfg)-1)

		for key, value := range cfg {
			if key != "type" {
				checkConfig[key] = value
			}
		}

		if err := check.ValidateFields(name, checkConfig); err != nil {
			return nil, fmt.Errorf("check #%d (%s): %w", i+1, name, err)
		}

		if err := check.ValidateCommonFields(checkConfig); err != nil {
			return nil, fmt.Errorf("check #%d (%s): %w", i+1, name, err)
		}

		chk, err := check.Build(name, checkConfig)
		if err != nil {
			return nil, fmt.Errorf("check #%d (%s): %w", i+1, name, err)
		}

		configured = append(configured, ConfiguredCheck{
			Config: cfg,
			Check:  chk,
		})
	}

	return configured, nil
}
