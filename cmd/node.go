package cmd

import (
	"github.com/spf13/cobra"
)

var nodeCmd = &cobra.Command{
	Use:     "node",
	Aliases: []string{"n", "nodes"},
	Short:   "Manage edge nodes",
	Long:    "Manage edge computing nodes: list, describe, label, and check status.",
}

func init() {
	rootCmd.AddCommand(nodeCmd)
}
