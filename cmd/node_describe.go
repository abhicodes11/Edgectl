package cmd

import (
	"fmt"
	"os"

	"edgectl/internal/mock"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var nodeDescribeOutput string

var nodeDescribeCmd = &cobra.Command{
	Use:   "describe [node-name]",
	Short: "Describe a specific node",
	Long: `Show detailed information about an edge node.

Example:
  edgectl node describe edge-node-1
  edgectl node describe edge-node-1 --output yaml`,
	Args: cobra.ExactArgs(1),
	RunE: runNodeDescribe,
}

func init() {
	nodeCmd.AddCommand(nodeDescribeCmd)
	nodeDescribeCmd.Flags().StringVarP(&nodeDescribeOutput, "output", "o", "", "output format (json|yaml), default is table")
}

func runNodeDescribe(cmd *cobra.Command, args []string) error {
	nodeName := args[0]
	nodes := mock.SampleNodes()
	node := mock.GetNodeByName(nodes, nodeName)
	if node == nil {
		return fmt.Errorf("node %q not found. Use 'edgectl node list' to see available nodes", nodeName)
	}

	out := nodeDescribeOutput
	if out == "" {
		out = GetOutputFormat()
	}

	switch out {
	case "json":
		return output.JSON(os.Stdout, node)
	case "yaml":
		return output.YAML(os.Stdout, node)
	default:
		// Table-like human-readable output
		fmt.Fprintf(os.Stdout, "Name:     %s\n", node.Name)
		fmt.Fprintf(os.Stdout, "Status:   %s\n", node.Status)
		fmt.Fprintf(os.Stdout, "Ready:    %v\n", node.Ready)
		fmt.Fprintf(os.Stdout, "Age:      %s\n", node.Age)
		fmt.Fprintf(os.Stdout, "Labels:\n")
		if len(node.Labels) == 0 {
			fmt.Fprintf(os.Stdout, "  <none>\n")
		} else {
			for k, v := range node.Labels {
				fmt.Fprintf(os.Stdout, "  %s=%s\n", k, v)
			}
		}
		return nil
	}
}
