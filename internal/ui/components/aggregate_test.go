package components_test

import (
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/tobgen/kube-collector/internal/collector"
	"github.com/tobgen/kube-collector/internal/ui/components"
)

func mockResults() []collector.ClusterResult {
	return []collector.ClusterResult{
		{
			Context: "prod-us", Label: "Production US", Group: "production",
			FetchedAt: time.Now(),
			Info:      &collector.ClusterInfo{Version: "1.28", GitVersion: "v1.28.0"},
			Nodes: []collector.NodeInfo{
				{Name: "node-1", Status: "Ready", KubeletVersion: "v1.28.0", CPU: "4", Memory: "16Gi"},
				{Name: "node-2", Status: "Ready", KubeletVersion: "v1.28.0", CPU: "8", Memory: "32Gi"},
			},
			Helm: []collector.HelmRelease{
				{Name: "argocd", Namespace: "argocd", Chart: "argo-cd", Version: "5.46.0", Status: "deployed"},
				{Name: "nginx", Namespace: "ingress", Chart: "ingress-nginx", Version: "4.7.1", Status: "deployed"},
			},
			Workloads: []collector.WorkloadInfo{
				{Name: "argocd-server", Namespace: "argocd", Kind: "Deployment", Replicas: 2, Ready: 2, Images: []string{"quay.io/argoproj/argocd:v2.8.0"}},
			},
		},
		{
			Context: "prod-eu", Label: "Production EU", Group: "production",
			FetchedAt: time.Now(),
			Info:      &collector.ClusterInfo{Version: "1.27", GitVersion: "v1.27.5"},
			Nodes: []collector.NodeInfo{
				{Name: "eu-node-1", Status: "Ready", KubeletVersion: "v1.27.5", CPU: "4", Memory: "16Gi"},
			},
			Helm: []collector.HelmRelease{
				{Name: "argocd", Namespace: "argocd", Chart: "argo-cd", Version: "5.45.0", Status: "deployed"},
				{Name: "cert-manager", Namespace: "cert-manager", Chart: "cert-manager", Version: "1.12.0", Status: "deployed"},
			},
			Workloads: []collector.WorkloadInfo{
				{Name: "argocd-server", Namespace: "argocd", Kind: "Deployment", Replicas: 1, Ready: 1, Images: []string{"quay.io/argoproj/argocd:v2.7.0"}},
			},
		},
		{
			Context: "staging", Label: "Staging",
			FetchedAt: time.Now(),
			Info:      &collector.ClusterInfo{Version: "1.28", GitVersion: "v1.28.0"},
			Helm: []collector.HelmRelease{
				{Name: "argocd", Namespace: "argocd", Chart: "argo-cd", Version: "5.46.0", Status: "deployed"},
			},
			Workloads: []collector.WorkloadInfo{
				{Name: "argocd-server", Namespace: "argocd", Kind: "Deployment", Replicas: 1, Ready: 1, Images: []string{"quay.io/argoproj/argocd:v2.8.0"}},
			},
		},
	}
}

func TestRenderAggregateHelm(t *testing.T) {
	results := mockResults()
	out := components.RenderAggregateHelm(results, 120)

	if !strings.Contains(out, "argocd") {
		t.Error("expected argocd in aggregate helm output")
	}
	if !strings.Contains(out, "5.46.0") {
		t.Error("expected version 5.46.0 in output")
	}
	if !strings.Contains(out, "5.45.0") {
		t.Error("expected version 5.45.0 in output (version drift)")
	}
	if !strings.Contains(out, "nginx") {
		t.Error("expected nginx in output")
	}
	if !strings.Contains(out, "—") {
		t.Error("expected dash for missing releases")
	}
}

func TestRenderAggregateHelmSameVersion(t *testing.T) {
	results := []collector.ClusterResult{
		{Context: "c1", Label: "C1", Helm: []collector.HelmRelease{{Name: "app", Namespace: "ns", Version: "1.0.0"}}},
		{Context: "c2", Label: "C2", Helm: []collector.HelmRelease{{Name: "app", Namespace: "ns", Version: "1.0.0"}}},
	}
	out := components.RenderAggregateHelm(results, 100)
	if !strings.Contains(out, "1.0.0") {
		t.Error("expected version in output")
	}
}

func TestRenderAggregateNodes(t *testing.T) {
	results := mockResults()
	out := components.RenderAggregateNodes(results, 120)

	if !strings.Contains(out, "Production US") {
		t.Error("expected cluster label in output")
	}
	if !strings.Contains(out, "2 nodes") {
		t.Error("expected node count for prod-us")
	}
	if !strings.Contains(out, "1 nodes") {
		t.Error("expected node count for prod-eu")
	}
}

func TestRenderAggregateWorkloads(t *testing.T) {
	results := mockResults()
	out := components.RenderAggregateWorkloads(results, 120)

	if !strings.Contains(out, "argocd-server") {
		t.Error("expected argocd-server in output")
	}
	if !strings.Contains(out, "v2.8.0") {
		t.Error("expected v2.8.0 image tag in output")
	}
	if !strings.Contains(out, "v2.7.0") {
		t.Error("expected v2.7.0 image tag in output (version drift)")
	}
}

func TestRenderAggregateHelmEmpty(t *testing.T) {
	out := components.RenderAggregateHelm(nil, 100)
	if !strings.Contains(out, "No cluster data") {
		t.Error("expected empty message")
	}
}

func TestRenderAggregateWithError(t *testing.T) {
	results := []collector.ClusterResult{
		{Context: "ok", Label: "OK", Helm: []collector.HelmRelease{{Name: "app", Namespace: "ns", Version: "1.0"}}},
		{Context: "fail", Label: "Fail", Error: fmt.Errorf("timeout")},
	}
	out := components.RenderAggregateHelm(results, 100)
	if !strings.Contains(out, "err") {
		t.Error("expected err marker for failed cluster")
	}
}
