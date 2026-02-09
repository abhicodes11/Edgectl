package cmd

import (
	"github.com/spf13/cobra"
)

var batchCmd = &cobra.Command{
	Use:     "batch",
	Aliases: []string{"b"},
	Short:   "Batch operations on nodes",
	Long:    "Perform batch enable, disable, and status operations on edge nodes with concurrency and timeout control.",
}

func init() {
	rootCmd.AddCommand(batchCmd)
}
