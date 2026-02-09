package cmd

import (
	"fmt"
	"os"
	"strings"

	"edgectl/internal/mock"
	"edgectl/pkg/node"
	"edgectl/pkg/output"

	"github.com/spf13/cobra"
)

var (
	workloadDeployImage    string
	workloadDeployNodes    string
	workloadDeployReplicas int
)

var workloadDeployCmd = &cobra.Command{
	Use:   "deploy",
	Short: "Deploy a workload to edge nodes",
	Long: `Deploy a container workload to specified edge nodes.

Examples:
  edgectl workload deploy --image nginx:latest --nodes node1,node2
  edgectl workload deploy --image redis:alpine --nodes node1,node2,node3 --replicas 3`,
	RunE: runWorkloadDeploy,
}

func init() {
	workloadCmd.AddCommand(workloadDeployCmd)
	workloadDeployCmd.Flags().StringVar(&workloadDeployImage, "image", "", "container image (required)")
	workloadDeployCmd.Flags().StringVar(&workloadDeployNodes, "nodes", "", "comma-separated list of target nodes (required)")
	workloadDeployCmd.Flags().IntVar(&workloadDeployReplicas, "replicas", 1, "number of replicas per node")
	workloadDeployCmd.MarkFlagRequired("image")
	workloadDeployCmd.MarkFlagRequired("nodes")
}

func runWorkloadDeploy(cmd *cobra.Command, args []string) error {
	if workloadDeployImage == "" {
		return fmt.Errorf("--image is required. Example: --image nginx:latest")
	}
	if workloadDeployNodes == "" {
		return fmt.Errorf("--nodes is required. Example: --nodes node1,node2")
	}

	nodes, err := node.ParseNodeList(workloadDeployNodes)
	if err != nil {
		return fmt.Errorf("invalid --nodes: %w", err)
	}

	if workloadDeployReplicas < 1 {
		workloadDeployReplicas = 1
	}

	// Validate nodes exist
	sampleNodes := mock.SampleNodes()
	for _, n := range nodes {
		if mock.GetNodeByName(sampleNodes, n) == nil {
			return fmt.Errorf("node %q not found. Use 'edgectl node list' to see available nodes", n)
		}
	}

	// Generate workload name from image
	name := workloadNameFromImage(workloadDeployImage)
	mock.SimulateDelay(200, 500)

	output.Success(os.Stdout, "Deployed workload %q (image: %s) to %d nodes with %d replicas each",
		name, workloadDeployImage, len(nodes), workloadDeployReplicas)
	fmt.Fprintf(os.Stdout, "Nodes: %s\n", strings.Join(nodes, ", "))
	return nil
}

func workloadNameFromImage(image string) string {
	// Extract name from image, e.g., nginx:latest -> nginx
	parts := strings.Split(image, "/")
	last := parts[len(parts)-1]
	if idx := strings.Index(last, ":"); idx > 0 {
		return last[:idx]
	}
	return last
}
