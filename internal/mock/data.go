package mock

import (
	"math/rand"
	"time"

	"edgectl/pkg/config"
)

// Node represents an edge node
type Node struct {
	Name   string            `json:"name" yaml:"name"`
	Status string            `json:"status" yaml:"status"`
	Labels map[string]string `json:"labels,omitempty" yaml:"labels,omitempty"`
	Age    string            `json:"age" yaml:"age"`
	Ready  bool              `json:"ready" yaml:"ready"`
}

// Workload represents a deployed workload
type Workload struct {
	Name      string   `json:"name" yaml:"name"`
	Image     string   `json:"image" yaml:"image"`
	Nodes     []string `json:"nodes" yaml:"nodes"`
	Replicas  int      `json:"replicas" yaml:"replicas"`
	Status    string   `json:"status" yaml:"status"`
	CreatedAt string   `json:"createdAt" yaml:"createdAt"`
}

// SampleNodes returns mock edge nodes for demonstration
func SampleNodes() []Node {
	return []Node{
		{Name: "edge-node-1", Status: "Ready", Labels: map[string]string{"region": "us-west", "zone": "zone-a"}, Age: "5d", Ready: true},
		{Name: "edge-node-2", Status: "Ready", Labels: map[string]string{"region": "us-west", "zone": "zone-b"}, Age: "3d", Ready: true},
		{Name: "edge-node-3", Status: "Ready", Labels: map[string]string{"region": "us-east", "zone": "zone-a"}, Age: "7d", Ready: true},
		{Name: "edge-node-4", Status: "NotReady", Labels: map[string]string{"region": "factory-west"}, Age: "1d", Ready: false},
		{Name: "edge-node-5", Status: "Ready", Labels: map[string]string{"region": "factory-west", "zone": "zone-1"}, Age: "10d", Ready: true},
		{Name: "edge-node-6", Status: "Ready", Labels: map[string]string{"region": "us-west"}, Age: "2d", Ready: true},
		{Name: "edge-node-7", Status: "Ready", Labels: map[string]string{"region": "us-east", "zone": "zone-b"}, Age: "4d", Ready: true},
		{Name: "edge-node-8", Status: "Ready", Labels: map[string]string{"region": "factory-west"}, Age: "6d", Ready: true},
		{Name: "edge-node-9", Status: "Ready", Labels: map[string]string{"region": "us-west", "zone": "zone-c"}, Age: "8d", Ready: true},
		{Name: "edge-node-10", Status: "Ready", Labels: map[string]string{"region": "us-east"}, Age: "12d", Ready: true},
	}
}

// SampleWorkloads returns mock workloads for demonstration
func SampleWorkloads() []Workload {
	return []Workload{
		{Name: "nginx-prod", Image: "nginx:latest", Nodes: []string{"edge-node-1", "edge-node-2"}, Replicas: 2, Status: "Running", CreatedAt: "2d ago"},
		{Name: "redis-cache", Image: "redis:7-alpine", Nodes: []string{"edge-node-3"}, Replicas: 1, Status: "Running", CreatedAt: "5d ago"},
		{Name: "metrics-collector", Image: "prom/node-exporter:latest", Nodes: []string{"edge-node-1", "edge-node-3", "edge-node-5"}, Replicas: 3, Status: "Running", CreatedAt: "1d ago"},
		{Name: "api-gateway", Image: "nginx:alpine", Nodes: []string{"edge-node-2", "edge-node-6"}, Replicas: 2, Status: "Running", CreatedAt: "3d ago"},
		{Name: "legacy-app", Image: "legacy:v1", Nodes: []string{"edge-node-4"}, Replicas: 1, Status: "Pending", CreatedAt: "6h ago"},
	}
}

// FilterNodesBySelector filters nodes by label selector (key=value)
func FilterNodesBySelector(nodes []Node, selector string) []Node {
	if selector == "" {
		return nodes
	}
	return FilterNodes(nodes, selector)
}

// FilterNodes filters nodes using selector logic from pkg/node
func FilterNodes(nodes []Node, selector string) []Node {
	key, value := config.ParseSelector(selector)
	if key == "" {
		return nodes
	}
	var result []Node
	for _, n := range nodes {
		if v, ok := n.Labels[key]; ok && v == value {
			result = append(result, n)
		}
	}
	return result
}

// GetNodeByName returns a node by name or nil
func GetNodeByName(nodes []Node, name string) *Node {
	for _, n := range nodes {
		if n.Name == name {
			return &n
		}
	}
	return nil
}

// GetWorkloadByName returns a workload by name or nil
func GetWorkloadByName(workloads []Workload, name string) *Workload {
	for _, w := range workloads {
		if w.Name == name {
			return &w
		}
	}
	return nil
}

// SimulateOperation simulates an operation with random delay and 90% success rate
func SimulateOperation() bool {
	// Simulate 100-500ms delay
	delay := 100 + rand.Intn(400)
	time.Sleep(time.Duration(delay) * time.Millisecond)
	// 90% success rate
	return rand.Float32() < 0.9
}

// SimulateDelay simulates network/operation delay
func SimulateDelay(minMs, maxMs int) {
	if maxMs <= minMs {
		maxMs = minMs + 100
	}
	delay := minMs + rand.Intn(maxMs-minMs)
	time.Sleep(time.Duration(delay) * time.Millisecond)
}
