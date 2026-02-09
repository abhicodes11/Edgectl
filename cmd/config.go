package cmd

import (
	"fmt"
	"os"

	"edgectl/pkg/config"

	"github.com/spf13/cobra"
)

var configViewCmd = &cobra.Command{
	Use:   "view",
	Short: "View current configuration",
	Long:  "Display the current edgectl configuration from config file and flags.",
	RunE:  runConfigView,
}

var configSetCmd = &cobra.Command{
	Use:   "set [key] [value]",
	Short: "Set a configuration value",
	Long: `Set a configuration value. Values are saved to ~/.edgectl/config.yaml.

Supported keys:
  default-output  Output format (table|json|yaml)
  concurrency     Default concurrency for batch operations
  timeout         Default timeout (e.g., 60s)`,
	Args: cobra.ExactArgs(2),
	RunE: runConfigSet,
}

var configCmd = &cobra.Command{
	Use:     "config",
	Aliases: []string{"cfg"},
	Short:   "Manage configuration",
	Long:    "View and modify edgectl configuration.",
}

func init() {
	rootCmd.AddCommand(configCmd)
	configCmd.AddCommand(configViewCmd)
	configCmd.AddCommand(configSetCmd)
}

func runConfigView(cmd *cobra.Command, args []string) error {
	cfg := globalConfig
	if cfg == nil {
		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			return err
		}
	}
	return configView(cfg)
}

func configView(cfg *config.Config) error {
	fmt.Fprintf(os.Stdout, "default-output: %s\n", cfg.DefaultOutput)
	fmt.Fprintf(os.Stdout, "concurrency: %d\n", cfg.Concurrency)
	fmt.Fprintf(os.Stdout, "timeout: %s\n", cfg.Timeout)
	if len(cfg.Nodes) > 0 {
		fmt.Fprintf(os.Stdout, "nodes:\n")
		for _, n := range cfg.Nodes {
			fmt.Fprintf(os.Stdout, "  - %s\n", n)
		}
	}
	if len(cfg.Selectors) > 0 {
		fmt.Fprintf(os.Stdout, "selectors:\n")
		for k, v := range cfg.Selectors {
			fmt.Fprintf(os.Stdout, "  %s: %s\n", k, v)
		}
	}
	return nil
}

func runConfigSet(cmd *cobra.Command, args []string) error {
	key, value := args[0], args[1]
	cfg := globalConfig
	if cfg == nil {
		var err error
		cfg, err = config.Load(cfgFile)
		if err != nil {
			return err
		}
	}

	switch key {
	case "default-output":
		if value != "table" && value != "json" && value != "yaml" {
			return fmt.Errorf("default-output must be table, json, or yaml")
		}
		cfg.DefaultOutput = value
	case "concurrency":
		var c int
		if _, err := fmt.Sscanf(value, "%d", &c); err != nil || c < 1 {
			return fmt.Errorf("concurrency must be a positive integer")
		}
		cfg.Concurrency = c
	case "timeout":
		if _, err := config.ParseDuration(value); err != nil {
			return fmt.Errorf("invalid timeout: %w", err)
		}
		cfg.Timeout = value
	default:
		return fmt.Errorf("unknown key %q. Supported: default-output, concurrency, timeout", key)
	}

	if err := cfg.Save(cfgFile); err != nil {
		return err
	}
	fmt.Fprintf(os.Stdout, "Set %s = %s\n", key, value)
	return nil
}
