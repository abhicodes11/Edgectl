package cmd

import (
	"fmt"
	"os"

	"edgectl/internal/mock"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var nodeStatusCmd = &cobra.Command{
	Use:   "status [node-name]",
	Short: "Check the status of a node",
	Long: `Check the current status of an edge node.

Example:
  edgectl node status edge-node-1`,
	Args: cobra.ExactArgs(1),
	RunE: runNodeStatus,
}

func init() {
	nodeCmd.AddCommand(nodeStatusCmd)
}

func runNodeStatus(cmd *cobra.Command, args []string) error {
	nodeName := args[0]
	nodes := mock.SampleNodes()
	node := mock.GetNodeByName(nodes, nodeName)
	if node == nil {
		return fmt.Errorf("node %q not found", nodeName)
	}

	// Simulate status check
	mock.SimulateDelay(100, 300)

	if node.Ready {
		output.Success(os.Stdout, "Node %s is %s", nodeName, node.Status)
	} else {
		output.Error(os.Stdout, "Node %s is %s", nodeName, node.Status)
	}
	return nil
}
