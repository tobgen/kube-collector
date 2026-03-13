package collector

import "testing"

func TestParseChartLabel(t *testing.T) {
	tests := []struct {
		label       string
		wantChart   string
		wantVersion string
	}{
		{"ingress-nginx-4.7.1", "ingress-nginx", "4.7.1"},
		{"cert-manager-1.12.0", "cert-manager", "1.12.0"},
		{"argo-cd-5.46.0", "argo-cd", "5.46.0"},
		{"prometheus-25.8.0", "prometheus", "25.8.0"},
		{"kube-state-metrics-5.15.2", "kube-state-metrics", "5.15.2"},
		{"my-app-0.1.0-rc1", "my-app", "0.1.0-rc1"},
		{"cert-manager-v1.17.1", "cert-manager", "v1.17.1"},
		{"trust-manager-v0.16.0", "trust-manager", "v0.16.0"},
		{"rook-ceph-v1.16.1", "rook-ceph", "v1.16.1"},
		{"nochart", "nochart", ""},
		{"", "", ""},
	}

	for _, tt := range tests {
		chart, version := parseChartLabel(tt.label)
		if chart != tt.wantChart || version != tt.wantVersion {
			t.Errorf("parseChartLabel(%q) = (%q, %q), want (%q, %q)",
				tt.label, chart, version, tt.wantChart, tt.wantVersion)
		}
	}
}

func TestHelmReleaseFromMetadataLabelsOnly(t *testing.T) {
	labels := map[string]string{
		"meta.helm.sh/release-name":      "my-release",
		"meta.helm.sh/release-namespace": "production",
		"helm.sh/chart":                  "my-chart-2.1.0",
		"app.kubernetes.io/version":      "1.5.0",
		"app.kubernetes.io/managed-by":   "Helm",
	}

	key, hr := helmReleaseFromMetadata(labels, nil, "default")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.name != "my-release" {
		t.Errorf("expected name my-release, got %s", key.name)
	}
	if key.namespace != "production" {
		t.Errorf("expected namespace production, got %s", key.namespace)
	}
	if hr.Chart != "my-chart" {
		t.Errorf("expected chart my-chart, got %s", hr.Chart)
	}
	if hr.Version != "2.1.0" {
		t.Errorf("expected version 2.1.0, got %s", hr.Version)
	}
	if hr.AppVersion != "1.5.0" {
		t.Errorf("expected app version 1.5.0, got %s", hr.AppVersion)
	}
}

func TestHelmReleaseFromMetadataAnnotationsOnly(t *testing.T) {
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "Helm",
	}
	annotations := map[string]string{
		"meta.helm.sh/release-name":      "anno-release",
		"meta.helm.sh/release-namespace": "anno-ns",
		"helm.sh/chart":                  "anno-chart-3.0.0",
		"app.kubernetes.io/version":      "2.0.0",
	}

	key, hr := helmReleaseFromMetadata(labels, annotations, "default")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.name != "anno-release" {
		t.Errorf("expected name anno-release, got %s", key.name)
	}
	if key.namespace != "anno-ns" {
		t.Errorf("expected namespace anno-ns, got %s", key.namespace)
	}
	if hr.Chart != "anno-chart" {
		t.Errorf("expected chart anno-chart, got %s", hr.Chart)
	}
	if hr.Version != "3.0.0" {
		t.Errorf("expected version 3.0.0, got %s", hr.Version)
	}
	if hr.AppVersion != "2.0.0" {
		t.Errorf("expected app version 2.0.0, got %s", hr.AppVersion)
	}
}

func TestHelmReleaseFromMetadataLabelsTakePrecedence(t *testing.T) {
	labels := map[string]string{
		"meta.helm.sh/release-name": "from-label",
	}
	annotations := map[string]string{
		"meta.helm.sh/release-name": "from-annotation",
	}

	key, _ := helmReleaseFromMetadata(labels, annotations, "default")
	if key.name != "from-label" {
		t.Errorf("expected labels to take precedence, got %s", key.name)
	}
}

func TestHelmReleaseFromMetadataNoReleaseName(t *testing.T) {
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "Helm",
	}
	key, _ := helmReleaseFromMetadata(labels, nil, "default")
	if key != nil {
		t.Error("expected nil key when release-name is missing")
	}
}

func TestHelmReleaseFromMetadataFallbackNamespace(t *testing.T) {
	annotations := map[string]string{
		"meta.helm.sh/release-name": "my-release",
	}
	key, _ := helmReleaseFromMetadata(nil, annotations, "fallback-ns")
	if key.namespace != "fallback-ns" {
		t.Errorf("expected fallback namespace, got %s", key.namespace)
	}
}

func TestHelmReleaseFromMetadataInstanceLabel(t *testing.T) {
	// Many charts only use app.kubernetes.io/instance + managed-by=Helm
	// without meta.helm.sh/release-name.
	labels := map[string]string{
		"app.kubernetes.io/managed-by": "Helm",
		"app.kubernetes.io/instance":   "my-release",
		"app.kubernetes.io/name":       "argocd-server",
		"app.kubernetes.io/version":    "2.9.0",
	}
	key, hr := helmReleaseFromMetadata(labels, nil, "argocd")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.name != "my-release" {
		t.Errorf("expected name my-release, got %s", key.name)
	}
	if hr.Chart != "argocd-server" {
		t.Errorf("expected chart argocd-server, got %s", hr.Chart)
	}
	if hr.AppVersion != "2.9.0" {
		t.Errorf("expected app version 2.9.0, got %s", hr.AppVersion)
	}
}

func TestHelmReleaseFromMetadataChartLabelOnly(t *testing.T) {
	// Some resources only have helm.sh/chart without release-name.
	labels := map[string]string{
		"helm.sh/chart": "ingress-nginx-4.7.1",
	}
	key, hr := helmReleaseFromMetadata(labels, nil, "ingress-nginx")
	if key == nil {
		t.Fatal("expected non-nil key")
	}
	if key.name != "ingress-nginx" {
		t.Errorf("expected name ingress-nginx, got %s", key.name)
	}
	if hr.Chart != "ingress-nginx" {
		t.Errorf("expected chart ingress-nginx, got %s", hr.Chart)
	}
	if hr.Version != "4.7.1" {
		t.Errorf("expected version 4.7.1, got %s", hr.Version)
	}
}

func TestHelmReleaseFromMetadataNotHelm(t *testing.T) {
	// Resources without any Helm indicators should return nil.
	labels := map[string]string{
		"app": "my-app",
	}
	key, _ := helmReleaseFromMetadata(labels, nil, "default")
	if key != nil {
		t.Error("expected nil key for non-Helm resource")
	}
}
