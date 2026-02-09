package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var (
	Version   = "0.1.0"
	BuildDate = "unknown"
	GitCommit = "unknown"
)

var versionCmd = &cobra.Command{
	Use:   "version",
	Short: "Print version information",
	Long:  "Print the edgectl version and build information.",
	RunE:  runVersion,
}

func init() {
	rootCmd.AddCommand(versionCmd)
}

func runVersion(cmd *cobra.Command, args []string) error {
	fmt.Fprintf(os.Stdout, "edgectl version %s\n", Version)
	fmt.Fprintf(os.Stdout, "  Build date: %s\n", BuildDate)
	fmt.Fprintf(os.Stdout, "  Git commit: %s\n", GitCommit)
	return nil
}
