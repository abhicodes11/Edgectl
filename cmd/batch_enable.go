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

	"github.com/schollz/progressbar/v3"
	"github.com/spf13/cobra"
)

var (
	batchEnableNodes       string
	batchEnableSelector    string
	batchEnableConcurrency int
)

var batchEnableCmd = &cobra.Command{
	Use:   "enable",
	Short: "Enable batch processing on nodes",
	Long: `Enable batch processing on specified nodes or nodes matching a selector.

Examples:
  edgectl batch enable --nodes node1,node2,node3
  edgectl batch enable --nodes node1,node2 --concurrency 5
  edgectl batch enable --selector region=us-west`,
	RunE: runBatchEnable,
}

func init() {
	batchCmd.AddCommand(batchEnableCmd)
	batchEnableCmd.Flags().StringVar(&batchEnableNodes, "nodes", "", "comma-separated list of nodes")
	batchEnableCmd.Flags().StringVar(&batchEnableSelector, "selector", "", "label selector (key=value)")
	batchEnableCmd.Flags().IntVar(&batchEnableConcurrency, "concurrency", 3, "max concurrent operations")
	batchEnableCmd.MarkFlagsMutuallyExclusive("nodes", "selector")
}

func runBatchEnable(cmd *cobra.Command, args []string) error {
	var nodes []string
	var err error

	if batchEnableNodes != "" && batchEnableSelector != "" {
		return fmt.Errorf("cannot use both --nodes and --selector; use one")
	}
	if batchEnableNodes == "" && batchEnableSelector == "" {
		return fmt.Errorf("either --nodes or --selector is required")
	}

	if batchEnableNodes != "" {
		nodes, err = node.ParseNodeList(batchEnableNodes)
		if err != nil {
			return err
		}
	} else {
		sampleNodes := mock.SampleNodes()
		filtered := mock.FilterNodesBySelector(sampleNodes, batchEnableSelector)
		for _, n := range filtered {
			nodes = append(nodes, n.Name)
		}
		if len(nodes) == 0 {
			return fmt.Errorf("no nodes match selector %q", batchEnableSelector)
		}
	}

	if batchEnableConcurrency < 1 {
		batchEnableConcurrency = 3
	}
	if globalConfig != nil && globalConfig.Concurrency > 0 && batchEnableConcurrency == 3 {
		batchEnableConcurrency = globalConfig.Concurrency
	}

	timeout, _ := time.ParseDuration("60s")
	if globalConfig != nil && globalConfig.Timeout != "" {
		if d, e := time.ParseDuration(globalConfig.Timeout); e == nil {
			timeout = d
		}
	}

	proc := batch.NewProcessor(batchEnableConcurrency, timeout)

	bar := progressbar.NewOptions(len(nodes),
		progressbar.OptionSetDescription("Enabling nodes..."),
		progressbar.OptionShowCount(),
		progressbar.OptionSetWidth(40),
	)

	op := func(ctx context.Context, nodeName string) (bool, string) {
		mock.SimulateOperation()
		success := mock.SimulateOperation()
		bar.Add(1)
		if success {
			return true, "enabled"
		}
		return false, "failed"
	}

	results := proc.Process(context.Background(), nodes, op)
	bar.Finish()
	bar.Clear()

	// Output results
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
