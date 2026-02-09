package batch

import (
	"context"
	"fmt"
	"sync"
	"time"
)

// Result represents the result of an operation on a single node
type Result struct {
	Node    string `json:"node" yaml:"node"`
	Success bool   `json:"success" yaml:"success"`
	Message string `json:"message,omitempty" yaml:"message,omitempty"`
}

// Processor processes batch operations with concurrency and timeout
type Processor struct {
	Concurrency int
	Timeout     time.Duration
}

// NewProcessor creates a new batch processor
func NewProcessor(concurrency int, timeout time.Duration) *Processor {
	if concurrency < 1 {
		concurrency = 1
	}
	return &Processor{Concurrency: concurrency, Timeout: timeout}
}

// Process executes the operation on each node with concurrency control
func (p *Processor) Process(ctx context.Context, nodes []string, op func(ctx context.Context, node string) (bool, string)) []Result {
	if p.Timeout > 0 {
		var cancel context.CancelFunc
		ctx, cancel = context.WithTimeout(ctx, p.Timeout)
		defer cancel()
	}

	sem := make(chan struct{}, p.Concurrency)
	var wg sync.WaitGroup
	results := make([]Result, len(nodes))
	var mu sync.Mutex

	for i, node := range nodes {
		wg.Add(1)
		go func(idx int, n string) {
			defer wg.Done()
			select {
			case <-ctx.Done():
				mu.Lock()
				results[idx] = Result{Node: n, Success: false, Message: ctx.Err().Error()}
				mu.Unlock()
				return
			case sem <- struct{}{}:
				defer func() { <-sem }()
			}

			success, msg := op(ctx, n)
			mu.Lock()
			results[idx] = Result{Node: n, Success: success, Message: msg}
			mu.Unlock()
		}(i, node)
	}

	wg.Wait()
	return results
}

// Summary returns a summary string of the results
func Summary(results []Result) string {
	var succeeded, failed int
	for _, r := range results {
		if r.Success {
			succeeded++
		} else {
			failed++
		}
	}
	return fmt.Sprintf("%d/%d succeeded, %d failed", succeeded, len(results), failed)
}
