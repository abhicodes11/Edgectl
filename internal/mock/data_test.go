package mock

import (
	"testing"
)

func TestSampleNodes(t *testing.T) {
	nodes := SampleNodes()
	if len(nodes) < 5 {
		t.Errorf("SampleNodes returned %d nodes, want at least 5", len(nodes))
	}
	for i, n := range nodes {
		if n.Name == "" {
			t.Errorf("nodes[%d].Name is empty", i)
		}
		if n.Status == "" {
			t.Errorf("nodes[%d].Status is empty", i)
		}
	}
}

func TestSampleWorkloads(t *testing.T) {
	wls := SampleWorkloads()
	if len(wls) < 3 {
		t.Errorf("SampleWorkloads returned %d workloads, want at least 3", len(wls))
	}
	for i, w := range wls {
		if w.Name == "" {
			t.Errorf("workloads[%d].Name is empty", i)
		}
		if w.Image == "" {
			t.Errorf("workloads[%d].Image is empty", i)
		}
	}
}

func TestFilterNodesBySelector(t *testing.T) {
	nodes := SampleNodes()
	filtered := FilterNodesBySelector(nodes, "region=us-west")
	if len(filtered) == 0 {
		t.Error("FilterNodesBySelector returned empty for region=us-west")
	}
	for _, n := range filtered {
		if n.Labels["region"] != "us-west" {
			t.Errorf("node %s has region %q, want us-west", n.Name, n.Labels["region"])
		}
	}
}

func TestFilterNodesBySelector_Empty(t *testing.T) {
	nodes := SampleNodes()
	filtered := FilterNodesBySelector(nodes, "")
	if len(filtered) != len(nodes) {
		t.Errorf("empty selector should return all nodes, got %d of %d", len(filtered), len(nodes))
	}
}

func TestGetNodeByName(t *testing.T) {
	nodes := SampleNodes()
	first := nodes[0]
	n := GetNodeByName(nodes, first.Name)
	if n == nil {
		t.Fatal("GetNodeByName returned nil for existing node")
	}
	if n.Name != first.Name {
		t.Errorf("GetNodeByName returned wrong node: %q", n.Name)
	}
}

func TestGetNodeByName_NotFound(t *testing.T) {
	nodes := SampleNodes()
	n := GetNodeByName(nodes, "nonexistent")
	if n != nil {
		t.Error("GetNodeByName should return nil for non-existent node")
	}
}
