package cmd

import (
	"fmt"
	"os"
	"time"

	"edgectl/internal/mock"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var workloadLogsFollow bool

var workloadLogsCmd = &cobra.Command{
	Use:   "logs [workload-name]",
	Short: "View workload logs",
	Long: `View logs for a workload. Use --follow to stream logs.

Examples:
  edgectl workload logs nginx-prod
  edgectl workload logs redis-cache --follow`,
	Args: cobra.ExactArgs(1),
	RunE: runWorkloadLogs,
}

func init() {
	workloadCmd.AddCommand(workloadLogsCmd)
	workloadLogsCmd.Flags().BoolVar(&workloadLogsFollow, "follow", false, "stream logs (Ctrl+C to stop)")
}

func runWorkloadLogs(cmd *cobra.Command, args []string) error {
	name := args[0]
	workloads := mock.SampleWorkloads()
	w := mock.GetWorkloadByName(workloads, name)
	if w == nil {
		return fmt.Errorf("workload %q not found", name)
	}

	mock.SimulateDelay(50, 150)

	// Mock log output
	logLines := []string{
		"2024-01-15T10:00:01Z [INFO] Starting workload...",
		"2024-01-15T10:00:02Z [INFO] Container ready",
		"2024-01-15T10:00:03Z [INFO] Listening on port 80",
		"2024-01-15T10:01:00Z [INFO] Request received",
		"2024-01-15T10:01:01Z [INFO] Response sent",
	}

	for _, line := range logLines {
		fmt.Fprintln(os.Stdout, line)
		if workloadLogsFollow {
			time.Sleep(200 * time.Millisecond)
		}
	}

	if workloadLogsFollow {
		output.Warn(os.Stdout, "Streaming stopped (mock mode - use Ctrl+C in real mode)")
	}
	return nil
}
