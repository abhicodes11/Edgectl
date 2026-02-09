package cmd

import (
	"os"
	"strings"

	"edgectl/internal/mock"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var nodeListSelector string
var nodeListOutput string

var nodeListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List edge nodes",
	Long: `List all edge nodes or filter by label selector.

Examples:
  edgectl node list
  edgectl node list --selector region=us-west
  edgectl node list --output json
  edgectl node list -o yaml`,
	RunE: runNodeList,
}

func init() {
	nodeCmd.AddCommand(nodeListCmd)
	nodeListCmd.Flags().StringVar(&nodeListSelector, "selector", "", "filter nodes by label (key=value)")
	nodeListCmd.Flags().StringVarP(&nodeListOutput, "output", "o", "table", "output format (table|json|yaml)")
}

func runNodeList(cmd *cobra.Command, args []string) error {
	nodes := mock.SampleNodes()
	if nodeListSelector != "" {
		nodes = mock.FilterNodesBySelector(nodes, nodeListSelector)
	}

	out := nodeListOutput
	if out == "table" {
		out = GetOutputFormat()
	}

	switch out {
	case "json":
		return output.JSON(os.Stdout, nodes)
	case "yaml":
		return output.YAML(os.Stdout, nodes)
	case "table":
		fallthrough
	default:
		headers := []string{"NAME", "STATUS", "LABELS", "AGE"}
		var rows [][]string
		for _, n := range nodes {
			labels := formatLabels(n.Labels)
			rows = append(rows, []string{n.Name, n.Status, labels, n.Age})
		}
		output.Table(os.Stdout, headers, rows, true)
		return nil
	}
}

func formatLabels(labels map[string]string) string {
	if len(labels) == 0 {
		return "<none>"
	}
	var parts []string
	for k, v := range labels {
		parts = append(parts, k+"="+v)
	}
	return strings.Join(parts, ", ")
}
