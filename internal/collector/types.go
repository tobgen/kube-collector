package collector

import "time"

// ClusterResult holds all collected data for a single cluster.
type ClusterResult struct {
	Context   string
	Label     string
	Group     string
	Info      *ClusterInfo
	Nodes     []NodeInfo
	Helm      []HelmRelease
	Workloads []WorkloadInfo
	Error     error
	FetchedAt time.Time
}

// ClusterInfo holds cluster version information.
type ClusterInfo struct {
	Version    string
	Platform   string
	GitVersion string
}

// NodeInfo holds information about a single node.
type NodeInfo struct {
	Name             string
	Status           string
	Roles            string
	KubeletVersion   string
	ContainerRuntime string
	OS               string
	Arch             string
	CPU              string
	Memory           string
	Age              time.Duration
}

// HelmRelease holds information about a single Helm release.
type HelmRelease struct {
	Name       string
	Namespace  string
	Chart      string
	Version    string
	AppVersion string
	Status     string
	Updated    time.Time
}

// WorkloadInfo holds information about a running workload.
type WorkloadInfo struct {
	Name      string
	Namespace string
	Kind      string
	Replicas  int32
	Ready     int32
	Images    []string
}
