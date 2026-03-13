package collector_test

import (
	"context"
	"fmt"
	"testing"
	"time"

	"github.com/tobgen/kube-collector/internal/collector"
	"github.com/tobgen/kube-collector/internal/config"
)

// MockCollector implements the Collector interface for testing.
type MockCollector struct {
	VersionFunc   func(ctx context.Context) (*collector.ClusterInfo, error)
	NodesFunc     func(ctx context.Context) ([]collector.NodeInfo, error)
	HelmFunc      func(ctx context.Context, ns []string) ([]collector.HelmRelease, error)
	WorkloadsFunc func(ctx context.Context, ns []string) ([]collector.WorkloadInfo, error)
}

func (m *MockCollector) GetVersion(ctx context.Context) (*collector.ClusterInfo, error) {
	if m.VersionFunc != nil {
		return m.VersionFunc(ctx)
	}
	return &collector.ClusterInfo{Version: "1.28", GitVersion: "v1.28.0", Platform: "linux/amd64"}, nil
}

func (m *MockCollector) GetNodes(ctx context.Context) ([]collector.NodeInfo, error) {
	if m.NodesFunc != nil {
		return m.NodesFunc(ctx)
	}
	return []collector.NodeInfo{
		{Name: "node-1", Status: "Ready", Roles: "control-plane", KubeletVersion: "v1.28.0", CPU: "4", Memory: "16.0Gi"},
		{Name: "node-2", Status: "Ready", Roles: "worker", KubeletVersion: "v1.28.0", CPU: "8", Memory: "32.0Gi"},
	}, nil
}

func (m *MockCollector) GetHelmReleases(ctx context.Context, ns []string, noSDK bool) ([]collector.HelmRelease, error) {
	if m.HelmFunc != nil {
		return m.HelmFunc(ctx, ns)
	}
	return []collector.HelmRelease{
		{Name: "nginx", Namespace: "ingress-nginx", Chart: "ingress-nginx", Version: "4.7.1", Status: "deployed"},
		{Name: "cert-manager", Namespace: "cert-manager", Chart: "cert-manager", Version: "1.12.0", Status: "deployed"},
	}, nil
}

func (m *MockCollector) GetWorkloads(ctx context.Context, ns []string) ([]collector.WorkloadInfo, error) {
	if m.WorkloadsFunc != nil {
		return m.WorkloadsFunc(ctx, ns)
	}
	return []collector.WorkloadInfo{
		{Name: "nginx-controller", Namespace: "ingress-nginx", Kind: "Deployment", Replicas: 2, Ready: 2, Images: []string{"registry.k8s.io/ingress-nginx/controller:v1.8.1"}},
	}, nil
}

func TestMockCollectorVersion(t *testing.T) {
	mock := &MockCollector{}
	info, err := mock.GetVersion(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if info.Version != "1.28" {
		t.Errorf("expected version 1.28, got %s", info.Version)
	}
}

func TestMockCollectorNodes(t *testing.T) {
	mock := &MockCollector{}
	nodes, err := mock.GetNodes(context.Background())
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(nodes) != 2 {
		t.Errorf("expected 2 nodes, got %d", len(nodes))
	}
	if nodes[0].Status != "Ready" {
		t.Errorf("expected node status Ready, got %s", nodes[0].Status)
	}
}

func TestMockCollectorHelm(t *testing.T) {
	mock := &MockCollector{}
	releases, err := mock.GetHelmReleases(context.Background(), []string{""}, false)
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(releases) != 2 {
		t.Errorf("expected 2 releases, got %d", len(releases))
	}
}

func TestMockCollectorWorkloads(t *testing.T) {
	mock := &MockCollector{}
	workloads, err := mock.GetWorkloads(context.Background(), []string{""})
	if err != nil {
		t.Fatalf("unexpected error: %v", err)
	}
	if len(workloads) != 1 {
		t.Errorf("expected 1 workload, got %d", len(workloads))
	}
	if workloads[0].Ready != workloads[0].Replicas {
		t.Errorf("expected all replicas ready")
	}
}

func TestMockCollectorError(t *testing.T) {
	mock := &MockCollector{
		VersionFunc: func(ctx context.Context) (*collector.ClusterInfo, error) {
			return nil, fmt.Errorf("connection refused")
		},
	}
	_, err := mock.GetVersion(context.Background())
	if err == nil {
		t.Fatal("expected error, got nil")
	}
}

func TestClusterResultTypes(t *testing.T) {
	result := collector.ClusterResult{
		Context:   "test",
		Label:     "Test Cluster",
		Group:     "testing",
		FetchedAt: time.Now(),
		Info:      &collector.ClusterInfo{Version: "1.28"},
		Nodes:     []collector.NodeInfo{{Name: "n1", Status: "Ready"}},
		Helm:      []collector.HelmRelease{{Name: "app", Status: "deployed"}},
		Workloads: []collector.WorkloadInfo{{Name: "web", Kind: "Deployment"}},
	}

	if result.Context != "test" {
		t.Errorf("unexpected context: %s", result.Context)
	}
	if result.Error != nil {
		t.Errorf("unexpected error: %v", result.Error)
	}
}

func TestResolvedContext(t *testing.T) {
	rc := config.ResolvedContext{
		Name:       "prod",
		Label:      "Production",
		Group:      "production",
		Namespaces: []string{"kube-system", "default"},
	}
	if rc.Name != "prod" {
		t.Errorf("unexpected name: %s", rc.Name)
	}
	if len(rc.Namespaces) != 2 {
		t.Errorf("expected 2 namespaces, got %d", len(rc.Namespaces))
	}
}
