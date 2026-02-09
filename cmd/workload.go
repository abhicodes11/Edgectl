package cmd

import (
	"github.com/spf13/cobra"
)

var workloadCmd = &cobra.Command{
	Use:     "workload",
	Aliases: []string{"w", "workloads"},
	Short:   "Manage workloads",
	Long:    "Manage workloads: deploy, delete, list, and view logs.",
}

func init() {
	rootCmd.AddCommand(workloadCmd)
}
