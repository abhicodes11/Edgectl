package cmd

import (
	"fmt"
	"os"

	"edgectl/internal/mock"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var workloadDeleteForce bool

var workloadDeleteCmd = &cobra.Command{
	Use:   "delete",
	Short: "Delete a workload",
	Long: `Delete a deployed workload.

Examples:
  edgectl workload delete --name nginx-prod
  edgectl workload delete --name redis-cache --force`,
	RunE: runWorkloadDelete,
}

func init() {
	workloadCmd.AddCommand(workloadDeleteCmd)
	workloadDeleteCmd.Flags().String("name", "", "workload name (required)")
	workloadDeleteCmd.Flags().BoolVar(&workloadDeleteForce, "force", false, "skip confirmation")
	workloadDeleteCmd.MarkFlagRequired("name")
}

func runWorkloadDelete(cmd *cobra.Command, args []string) error {
	name, _ := cmd.Flags().GetString("name")
	if name == "" {
		return fmt.Errorf("--name is required")
	}

	workloads := mock.SampleWorkloads()
	w := mock.GetWorkloadByName(workloads, name)
	if w == nil {
		return fmt.Errorf("workload %q not found. Use 'edgectl workload list' to see available workloads", name)
	}

	if !workloadDeleteForce {
		return fmt.Errorf("use --force to confirm deletion of workload %q", name)
	}

	mock.SimulateDelay(100, 300)
	output.Success(os.Stdout, "Deleted workload %q", name)
	return nil
}
