package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"gopkg.in/yaml.v3"
)

// ParseDuration parses a duration string (e.g., "60s", "5m")
func ParseDuration(s string) (time.Duration, error) {
	return time.ParseDuration(s)
}

// Config represents the edgectl configuration
type Config struct {
	DefaultOutput string   `yaml:"default-output"`
	Concurrency   int      `yaml:"concurrency"`
	Timeout       string   `yaml:"timeout"`
	Nodes         []string `yaml:"nodes"`
	Selectors     map[string]string `yaml:"selectors"`
}

// DefaultConfig returns the default configuration
func DefaultConfig() *Config {
	return &Config{
		DefaultOutput: "table",
		Concurrency:   5,
		Timeout:       "60s",
		Nodes:         []string{},
		Selectors:     make(map[string]string),
	}
}

// Load loads configuration from the given path
func Load(path string) (*Config, error) {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return DefaultConfig(), nil
		}
		path = filepath.Join(home, ".edgectl", "config.yaml")
	}

	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return DefaultConfig(), nil
		}
		return nil, fmt.Errorf("failed to read config: %w", err)
	}

	var cfg Config
	if err := yaml.Unmarshal(data, &cfg); err != nil {
		return nil, fmt.Errorf("failed to parse config: %w", err)
	}

	if cfg.Selectors == nil {
		cfg.Selectors = make(map[string]string)
	}
	return &cfg, nil
}

// Save saves configuration to the given path
func (c *Config) Save(path string) error {
	if path == "" {
		home, err := os.UserHomeDir()
		if err != nil {
			return err
		}
		path = filepath.Join(home, ".edgectl", "config.yaml")
	}

	dir := filepath.Dir(path)
	if err := os.MkdirAll(dir, 0755); err != nil {
		return fmt.Errorf("failed to create config directory: %w", err)
	}

	data, err := yaml.Marshal(c)
	if err != nil {
		return fmt.Errorf("failed to marshal config: %w", err)
	}

	return os.WriteFile(path, data, 0600)
}

// ParseSelector parses a key=value selector string, returns key and value
func ParseSelector(selector string) (key, value string) {
	parts := strings.SplitN(selector, "=", 2)
	if len(parts) != 2 {
		return "", ""
	}
	return strings.TrimSpace(parts[0]), strings.TrimSpace(parts[1])
}

// GetConfigDir returns the edgectl config directory
func GetConfigDir() (string, error) {
	home, err := os.UserHomeDir()
	if err != nil {
		return "", err
	}
	return filepath.Join(home, ".edgectl"), nil
}
