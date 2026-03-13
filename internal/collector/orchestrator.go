package collector

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/tobgen/kube-collector/internal/config"
)

// Orchestrator manages concurrent data collection across clusters.
type Orchestrator struct {
	NoHelmSDK bool
}

// NewOrchestrator creates a new Orchestrator.
func NewOrchestrator() *Orchestrator {
	return &Orchestrator{}
}

// CollectAll fetches data from all resolved contexts concurrently.
func (o *Orchestrator) CollectAll(ctx context.Context, contexts []config.ResolvedContext) []ClusterResult {
	results := make([]ClusterResult, len(contexts))
	var wg sync.WaitGroup

	for i, rc := range contexts {
		wg.Add(1)
		go func(idx int, rc config.ResolvedContext) {
			defer wg.Done()
			results[idx] = o.collectOne(ctx, rc)
		}(i, rc)
	}

	wg.Wait()
	return results
}

func (o *Orchestrator) collectOne(ctx context.Context, rc config.ResolvedContext) ClusterResult {
	result := ClusterResult{
		Context:   rc.Name,
		Label:     rc.Label,
		Group:     rc.Group,
		FetchedAt: time.Now(),
	}

	coll, err := NewKubeCollector(rc.Name)
	if err != nil {
		result.Error = err
		return result
	}

	// Fetch all 4 data types concurrently. Each goroutine writes to its own
	// field so no mutex is needed for the result fields. Errors are collected
	// independently to preserve partial results — a Helm failure should not
	// cancel or lose the node data.
	var wg sync.WaitGroup
	var mu sync.Mutex
	var errs []string

	recordErr := func(source string, err error) {
		mu.Lock()
		errs = append(errs, fmt.Sprintf("%s: %s", source, err))
		mu.Unlock()
	}

	wg.Add(4)

	go func() {
		defer wg.Done()
		info, err := coll.GetVersion(ctx)
		if err != nil {
			recordErr("version", err)
			return
		}
		result.Info = info
	}()

	go func() {
		defer wg.Done()
		nodes, err := coll.GetNodes(ctx)
		if err != nil {
			recordErr("nodes", err)
			return
		}
		result.Nodes = nodes
	}()

	go func() {
		defer wg.Done()
		releases, err := coll.GetHelmReleases(ctx, rc.Namespaces, o.NoHelmSDK)
		if err != nil {
			recordErr("helm", err)
		}
		// Helm returns partial results alongside the error.
		if len(releases) > 0 {
			result.Helm = releases
		}
	}()

	go func() {
		defer wg.Done()
		workloads, err := coll.GetWorkloads(ctx, rc.Namespaces)
		if err != nil {
			recordErr("workloads", err)
		}
		// Workloads returns partial results alongside the error.
		if len(workloads) > 0 {
			result.Workloads = workloads
		}
	}()

	wg.Wait()

	if len(errs) > 0 {
		result.Error = fmt.Errorf("%s", strings.Join(errs, "; "))
	}

	return result
}
