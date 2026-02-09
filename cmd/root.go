package cmd

import (
	"fmt"
	"os"

	"edgectl/pkg/config"

	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

var (
	cfgFile      string
	verbose      bool
	outputFormat string
	kubeconfig   string
	globalConfig *config.Config
)

var rootCmd = &cobra.Command{
	Use:   "edgectl",
	Short: "CLI tool for edge node management",
	Long: `edgectl is a command-line tool for managing edge computing nodes and workloads.

It provides commands for:
  - Node management: list, describe, label, and check node status
  - Workload management: deploy, delete, list workloads and view logs
  - Batch operations: enable/disable nodes with concurrency and timeout control

Examples:
  edgectl node list
  edgectl node list --selector region=us-west
  edgectl workload deploy --image nginx:latest --nodes node1,node2
  edgectl batch enable --nodes node1,node2 --concurrency 3`,
	PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
		cfg, err := config.Load(cfgFile)
		if err != nil {
			return err
		}
		globalConfig = cfg

		// Override config with flags if set
		if cmd.Flags().Changed("output") {
			globalConfig.DefaultOutput = outputFormat
		}

		return nil
	},
}

func init() {
	cobra.OnInitialize(initConfig)

	rootCmd.PersistentFlags().StringVar(&cfgFile, "config", "", "config file (default is $HOME/.edgectl/config.yaml)")
	rootCmd.PersistentFlags().StringVar(&kubeconfig, "kubeconfig", "", "path to kubeconfig file (default is $HOME/.kube/config)")
	rootCmd.PersistentFlags().BoolVarP(&verbose, "verbose", "v", false, "verbose output")
	rootCmd.PersistentFlags().StringVarP(&outputFormat, "output", "o", "table", "output format (table|json|yaml)")

	// Bind to viper for config file overrides
	viper.BindPFlag("config", rootCmd.PersistentFlags().Lookup("config"))
	viper.BindPFlag("verbose", rootCmd.PersistentFlags().Lookup("verbose"))
	viper.BindPFlag("output", rootCmd.PersistentFlags().Lookup("output"))
}

func initConfig() {
	if cfgFile != "" {
		viper.SetConfigFile(cfgFile)
	} else {
		home, err := os.UserHomeDir()
		if err == nil {
			viper.AddConfigPath(home + "/.edgectl")
			viper.SetConfigType("yaml")
			viper.SetConfigName("config")
		}
	}
}

// Execute runs the root command
func Execute() error {
	return rootCmd.Execute()
}

// GetOutputFormat returns the current output format
func GetOutputFormat() string {
	if globalConfig != nil && outputFormat == "table" {
		return globalConfig.DefaultOutput
	}
	return outputFormat
}

// IsVerbose returns whether verbose mode is enabled
func IsVerbose() bool {
	return verbose
}

// Fatal prints error and exits with code 1
func Fatal(err error) {
	fmt.Fprintf(os.Stderr, "Error: %v\n", err)
	os.Exit(1)
}

// InvalidInput prints error and exits with code 2
func InvalidInput(msg string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, "Invalid input: "+msg+"\n", args...)
	os.Exit(2)
}
