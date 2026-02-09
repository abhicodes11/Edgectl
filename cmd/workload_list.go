package cmd

import (
	"fmt"
	"os"
	"strings"

	"edgectl/internal/mock"
	"edgectl/pkg/config"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var workloadListSelector string

var workloadListCmd = &cobra.Command{
	Use:     "list",
	Aliases: []string{"ls"},
	Short:   "List workloads",
	Long: `List all workloads or filter by selector.

Examples:
  edgectl workload list
  edgectl workload list --selector region=us-west`,
	RunE: runWorkloadList,
}

func init() {
	workloadCmd.AddCommand(workloadListCmd)
	workloadListCmd.Flags().StringVar(&workloadListSelector, "selector", "", "filter workloads by label (key=value)")
}

func runWorkloadList(cmd *cobra.Command, args []string) error {
	workloads := mock.SampleWorkloads()

	// Simple selector filter by workload name prefix or image
	if workloadListSelector != "" {
		key, value := config.ParseSelector(workloadListSelector)
		var filtered []mock.Workload
		for _, w := range workloads {
			if key == "name" && strings.HasPrefix(w.Name, value) {
				filtered = append(filtered, w)
			} else if key == "image" && strings.Contains(w.Image, value) {
				filtered = append(filtered, w)
			} else if key == "status" && w.Status == value {
				filtered = append(filtered, w)
			}
		}
		if len(filtered) > 0 {
			workloads = filtered
		}
	}

	out := GetOutputFormat()
	switch out {
	case "json":
		return output.JSON(os.Stdout, workloads)
	case "yaml":
		return output.YAML(os.Stdout, workloads)
	default:
		headers := []string{"NAME", "IMAGE", "NODES", "REPLICAS", "STATUS", "AGE"}
		var rows [][]string
		for _, w := range workloads {
			nodes := strings.Join(w.Nodes, ",")
			if len(nodes) > 20 {
				nodes = nodes[:17] + "..."
			}
			rows = append(rows, []string{
				w.Name, w.Image, nodes,
				fmt.Sprintf("%d", w.Replicas), w.Status, w.CreatedAt,
			})
		}
		output.Table(os.Stdout, headers, rows, true)
		return nil
	}
}
