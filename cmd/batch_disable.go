package cmd

import (
	"context"
	"fmt"
	"os"
	"time"

	"edgectl/internal/mock"
	"edgectl/pkg/batch"
	"edgectl/pkg/output"

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var (
	batchDisableSelector string
	batchDisableTimeout  string
)

var batchDisableCmd = &cobra.Command{
	Use:   "disable",
	Short: "Disable batch processing on nodes",
	Long: `Disable batch processing on nodes matching a selector.

Examples:
  edgectl batch disable --selector region=west
  edgectl batch disable --selector region=factory-west --timeout 30s`,
	RunE: runBatchDisable,
}

func init() {
	batchCmd.AddCommand(batchDisableCmd)
	batchDisableCmd.Flags().StringVar(&batchDisableSelector, "selector", "", "label selector (key=value) (required)")
	batchDisableCmd.Flags().StringVar(&batchDisableTimeout, "timeout", "60s", "operation timeout")
	batchDisableCmd.MarkFlagRequired("selector")
}

func runBatchDisable(cmd *cobra.Command, args []string) error {
	if batchDisableSelector == "" {
		return fmt.Errorf("--selector is required")
	}

	sampleNodes := mock.SampleNodes()
	filtered := mock.FilterNodesBySelector(sampleNodes, batchDisableSelector)
	var nodes []string
	for _, n := range filtered {
		nodes = append(nodes, n.Name)
	}
	if len(nodes) == 0 {
		return fmt.Errorf("no nodes match selector %q", batchDisableSelector)
	}

	timeout, err := time.ParseDuration(batchDisableTimeout)
	if err != nil {
		return fmt.Errorf("invalid timeout %q: %w", batchDisableTimeout, err)
	}

	proc := batch.NewProcessor(3, timeout)

	bar := progressbar.NewOptions(len(nodes),
		progressbar.OptionSetDescription("Disabling nodes..."),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(40),
	)

	op := func(ctx context.Context, nodeName string) (bool, string) {
		mock.SimulateOperation()
		success := mock.SimulateOperation()
		bar.Add(1)
		if success {
			return true, "disabled"
		}
		return false, "failed"
	}

	results := proc.Process(context.Background(), nodes, op)
	bar.Finish()
	bar.Clear()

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
			status := "Failed"
			if r.Success {
				status = "Success"
			}
			rows = append(rows, []string{r.Node, status, r.Message})
		}
		output.Table(os.Stdout, headers, rows, true)
		output.Success(os.Stdout, batch.Summary(results))
		return nil
	}
}
