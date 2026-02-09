package cmd

import (
	"fmt"

	"edgectl/internal/mock"
	"edgectl/pkg/node"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var nodeLabelCmd = &cobra.Command{
	Use:   "label [node-name] [key=value]",
	Short: "Add or update a label on a node",
	Long: `Add or update a label on an edge node.

Example:
  edgectl node label edge-node-1 environment=production
  edgectl node label edge-node-2 zone=zone-a`,
	Args: cobra.ExactArgs(2),
	RunE: runNodeLabel,
}

func init() {
	nodeCmd.AddCommand(nodeLabelCmd)
}

func runNodeLabel(cmd *cobra.Command, args []string) error {
	nodeName := args[0]
	label := args[1]

	key, value, err := node.ParseSelector(label)
	if err != nil {
		return fmt.Errorf("invalid label format: %w. Expected key=value", err)
	}

	nodes := mock.SampleNodes()
	n := mock.GetNodeByName(nodes, nodeName)
	if n == nil {
		return fmt.Errorf("node %q not found", nodeName)
	}

	if n.Labels == nil {
		n.Labels = make(map[string]string)
	}
	n.Labels[key] = value

	output.Success(cmd.OutOrStdout(), "Label %s=%s added/updated on node %s", key, value, nodeName)
	return nil
}
