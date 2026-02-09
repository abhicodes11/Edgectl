package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"edgectl/internal/mock"
	"edgectl/pkg/batch"
	"edgectl/pkg/node"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var batchStatusNodes string

var batchStatusCmd = &cobra.Command{
	Use:   "status",
	Short: "Check batch operation status for nodes",
	Long: `Check the batch operation status for specified nodes.

Example:
  edgectl batch status --nodes node1,node2,node3
  edgectl batch status --nodes node1,node2 --output json`,
	RunE: runBatchStatus,
}

func init() {
	batchCmd.AddCommand(batchStatusCmd)
	batchStatusCmd.Flags().StringVar(&batchStatusNodes, "nodes", "", "comma-separated list of nodes (required)")
	batchStatusCmd.MarkFlagRequired("nodes")
}

func runBatchStatus(cmd *cobra.Command, args []string) error {
	nodes, err := node.ParseNodeList(batchStatusNodes)
	if err != nil {
		return err
	}

	proc := batch.NewProcessor(len(nodes), 10*time.Second)

	op := func(ctx context.Context, nodeName string) (bool, string) {
		mock.SimulateDelay(50, 150)
		n := mock.GetNodeByName(mock.SampleNodes(), nodeName)
		if n == nil {
			return false, "node not found"
		}
		if n.Ready {
			return true, "enabled"
		}
		return false, "disabled"
	}

	results := proc.Process(context.Background(), nodes, op)

	out := GetOutputFormat()
	switch out {
	case "json":
		return output.JSON(os.Stdout, results)
	case "yaml":
		return output.YAML(os.Stdout, results)
	default:
		headers := []string{"NODE", "STATUS", "MESSAGE"}
		var rows [][]string
		for _, r := range results {
			status := "Disabled"
			if r.Success {
				status = "Enabled"
			}
			rows = append(rows, []string{r.Node, status, r.Message})
		}
		output.Table(os.Stdout, headers, rows, true)
		fmt.Fprintf(os.Stdout, "\nSummary: %s\n", batch.Summary(results))
		return nil
	}
}
