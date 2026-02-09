package batch

import (
	"context"
	"testing"
	"time"
)

func TestNewProcessor(t *testing.T) {
	p := NewProcessor(5, 10*time.Second)
	if p.Concurrency != 5 {
		t.Errorf("Concurrency = %d, want 5", p.Concurrency)
	}
	if p.Timeout != 10*time.Second {
		t.Errorf("Timeout = %v, want 10s", p.Timeout)
	}
}

func TestNewProcessor_DefaultConcurrency(t *testing.T) {
	p := NewProcessor(0, 0)
	if p.Concurrency != 1 {
		t.Errorf("Concurrency = %d, want 1 when 0", p.Concurrency)
	}
}

func TestProcess(t *testing.T) {
	p := NewProcessor(2, 0)
	nodes := []string{"n1", "n2", "n3"}
	op := func(ctx context.Context, node string) (bool, string) {
		return true, "ok"
	}
	results := p.Process(context.Background(), nodes, op)
	if len(results) != 3 {
		t.Fatalf("got %d results, want 3", len(results))
	}
	for i, r := range results {
		if r.Node != nodes[i] {
			t.Errorf("result[%d].Node = %q, want %q", i, r.Node, nodes[i])
		}
		if !r.Success {
			t.Errorf("result[%d].Success = false, want true", i)
		}
	}
}

func TestSummary(t *testing.T) {
	results := []Result{
		{Node: "n1", Success: true},
		{Node: "n2", Success: true},
		{Node: "n3", Success: false},
	}
	s := Summary(results)
	if s != "2/3 succeeded, 1 failed" {
		t.Errorf("Summary = %q, want '2/3 succeeded, 1 failed'", s)
	}
}
