package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

// AllTargets lists the 5 supported AI coding agent ecosystems.
var AllTargets = []string{"claude", "cursor", "codex", "copilot", "windsurf"}

// Config controls ruleweld compilation targets and CI lint thresholds.
type Config struct {
	RulesDir        string   `json:"rules_dir,omitempty"`
	Targets         []string `json:"targets,omitempty"`
	MaxAlwaysTokens int      `json:"max_always_tokens,omitempty"`
	MaxRuleTokens   int      `json:"max_rule_tokens,omitempty"`
	FailOnDeadGlob  *bool    `json:"fail_on_dead_glob,omitempty"`
	FailOnDrift     *bool    `json:"fail_on_drift,omitempty"`
}

// Defaults fills sensible defaults for unspecified fields.
func (c *Config) Defaults() {
	if strings.TrimSpace(c.RulesDir) == "" {
		c.RulesDir = ".agents/rules"
	}
	if len(c.Targets) == 0 {
		c.Targets = append([]string(nil), AllTargets...)
	} else {
		norm := make([]string, 0, len(c.Targets))
		seen := make(map[string]bool)
		for _, t := range c.Targets {
			tl := strings.ToLower(strings.TrimSpace(t))
			if tl != "" && !seen[tl] {
				seen[tl] = true
				norm = append(norm, tl)
			}
		}
		c.Targets = norm
	}
	if c.MaxAlwaysTokens <= 0 {
		c.MaxAlwaysTokens = 4000
	}
	if c.MaxRuleTokens <= 0 {
		c.MaxRuleTokens = 1200
	}
	if c.FailOnDeadGlob == nil {
		t := true
		c.FailOnDeadGlob = &t
	}
	if c.FailOnDrift == nil {
		t := true
		c.FailOnDrift = &t
	}
}

// DeadGlobIsError reports whether dead globs fail CI checks.
func (c *Config) DeadGlobIsError() bool {
	return c.FailOnDeadGlob == nil || *c.FailOnDeadGlob
}

// DriftIsError reports whether target drift fails CI checks.
func (c *Config) DriftIsError() bool {
	return c.FailOnDrift == nil || *c.FailOnDrift
}

// Validate checks target names and numeric bounds.
func (c *Config) Validate() error {
	c.Defaults()
	valid := make(map[string]bool, len(AllTargets))
	for _, t := range AllTargets {
		valid[t] = true
	}
	for _, t := range c.Targets {
		if !valid[t] {
			return fmt.Errorf("unknown target %q (supported: %s)", t, strings.Join(AllTargets, ", "))
		}
	}
	return nil
}

// LoadFromDir loads <dir>/ruleweld.json if present, or returns defaults when absent.
func LoadFromDir(dir string) (*Config, error) {
	p := filepath.Join(dir, "ruleweld.json")
	data, err := os.ReadFile(p)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			cfg := &Config{}
			cfg.Defaults()
			return cfg, nil
		}
		return nil, fmt.Errorf("read %s: %w", p, err)
	}
	var cfg Config
	if err := json.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("parse %s: %w", p, err)
	}
	if err := cfg.Validate(); err != nil {
		return nil, err
	}
	return &cfg, nil
}

// Save writes cfg formatted as JSON to path.
func Save(path string, cfg *Config) error {
	cfg.Defaults()
	b, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		return err
	}
	b = append(b, '\n')
	return os.WriteFile(path, b, 0o644)
}
