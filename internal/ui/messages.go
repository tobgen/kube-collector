package ui

import "github.com/tobgen/kube-collector/internal/collector"

// ResultsMsg is sent when cluster data collection completes.
type ResultsMsg struct {
	Results []collector.ClusterResult
}

// ErrorMsg is sent when a fatal error occurs.
type ErrorMsg struct {
	Err error
}

// Tab represents a detail panel tab.
type Tab int

const (
	TabOverview Tab = iota
	TabHelm
	TabNodes
	TabWorkloads
)

func (t Tab) String() string {
	switch t {
	case TabOverview:
		return "Overview"
	case TabHelm:
		return "Helm"
	case TabNodes:
		return "Nodes"
	case TabWorkloads:
		return "Workloads"
	default:
		return ""
	}
}

var allTabs = []Tab{TabOverview, TabHelm, TabNodes, TabWorkloads}
