package config

import (
	"fmt"
	"os"
	"time"

	"gopkg.in/yaml.v3"
)

// Monitor represents a single Uptime Kuma push monitor
type Monitor struct {
	Name     string        `yaml:"name"`
	PushURL  string        `yaml:"push_url"`
	Interval time.Duration `yaml:"interval"`
	Timeout  time.Duration `yaml:"timeout"`
}

// Config represents the application configuration
type Config struct {
	LogLevel string    `yaml:"log_level"`
	Monitors []Monitor `yaml:"monitors"`
}

// DefaultConfig returns a config with sensible defaults
func DefaultConfig() *Config {
	return &Config{
		LogLevel: "info",
		Monitors: []Monitor{},
	}
}

// Load reads configuration from a YAML file and applies environment variable overrides
func Load(path string) (*Config, error) {
	cfg := DefaultConfig()

	// Read config file if it exists
	if path != "" {
		data, err := os.ReadFile(path)
		if err != nil {
			if !os.IsNotExist(err) {
				return nil, fmt.Errorf("failed to read config file: %w", err)
			}
			// File doesn't exist, use defaults + env vars
		} else {
			if err := yaml.Unmarshal(data, cfg); err != nil {
				return nil, fmt.Errorf("failed to parse config file: %w", err)
			}
		}
	}

	// Apply environment variable overrides
	applyEnvOverrides(cfg)

	// Apply defaults for monitors
	for i := range cfg.Monitors {
		if cfg.Monitors[i].Interval == 0 {
			cfg.Monitors[i].Interval = 60 * time.Second
		}
		if cfg.Monitors[i].Timeout == 0 {
			cfg.Monitors[i].Timeout = 10 * time.Second
		}
		if cfg.Monitors[i].Name == "" {
			cfg.Monitors[i].Name = fmt.Sprintf("monitor-%d", i+1)
		}
	}

	// Validate
	if err := cfg.Validate(); err != nil {
		return nil, err
	}

	return cfg, nil
}

// applyEnvOverrides applies environment variable overrides to the config
// Supports simple single-monitor setup via env vars
func applyEnvOverrides(cfg *Config) {
	// Log level override
	if level := os.Getenv("UPTIME_KUMA_LOG_LEVEL"); level != "" {
		cfg.LogLevel = level
	}

	// Simple single-monitor setup via env vars
	pushURL := os.Getenv("UPTIME_KUMA_URL")
	if pushURL != "" {
		interval := 60 * time.Second
		if envInterval := os.Getenv("UPTIME_KUMA_INTERVAL"); envInterval != "" {
			if d, err := time.ParseDuration(envInterval); err == nil {
				interval = d
			}
		}

		timeout := 10 * time.Second
		if envTimeout := os.Getenv("UPTIME_KUMA_TIMEOUT"); envTimeout != "" {
			if d, err := time.ParseDuration(envTimeout); err == nil {
				timeout = d
			}
		}

		name := os.Getenv("UPTIME_KUMA_NAME")
		if name == "" {
			name = "env-monitor"
		}

		// Add or replace first monitor
		envMonitor := Monitor{
			Name:     name,
			PushURL:  pushURL,
			Interval: interval,
			Timeout:  timeout,
		}

		if len(cfg.Monitors) == 0 {
			cfg.Monitors = []Monitor{envMonitor}
		} else {
			// Prepend env monitor
			cfg.Monitors = append([]Monitor{envMonitor}, cfg.Monitors...)
		}
	}
}

// Validate checks if the configuration is valid
func (c *Config) Validate() error {
	if len(c.Monitors) == 0 {
		return fmt.Errorf("no monitors configured. Set UPTIME_KUMA_URL or add monitors in config file")
	}

	for i, m := range c.Monitors {
		if m.PushURL == "" {
			return fmt.Errorf("monitor %d (%s): push_url is required", i+1, m.Name)
		}
		if m.Interval < time.Second {
			return fmt.Errorf("monitor %d (%s): interval must be at least 1s", i+1, m.Name)
		}
		if m.Timeout < time.Millisecond*100 {
			return fmt.Errorf("monitor %d (%s): timeout must be at least 100ms", i+1, m.Name)
		}
	}

	return nil
}
