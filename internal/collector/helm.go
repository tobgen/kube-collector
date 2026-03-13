package collector

import (
	"context"
	"fmt"
	"strings"

	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"

	"helm.sh/helm/v3/pkg/action"
	"helm.sh/helm/v3/pkg/cli"
	"helm.sh/helm/v3/pkg/release"
)

// Helm storage drivers in order of preference.
var helmDrivers = []string{"secrets", "configmaps"}

// GetHelmReleases retrieves Helm releases across the given namespaces.
// It tries the Helm SDK first (requires secrets or configmaps RBAC), and
// falls back to label-based discovery from workload resources if the SDK
// returns no results or encounters permission errors.
func (kc *KubeCollector) GetHelmReleases(ctx context.Context, namespaces []string, noSDK bool) ([]HelmRelease, error) {
	DebugLog.Printf("[helm] context=%s namespaces=%v noSDK=%v", kc.contextName, namespaces, noSDK)

	if !noSDK {
		releases, sdkErr := kc.getHelmViaSDK(namespaces)
		DebugLog.Printf("[helm] SDK result: %d releases, err=%v", len(releases), sdkErr)
		if len(releases) > 0 {
			return releases, sdkErr
		}
		DebugLog.Printf("[helm] SDK returned no results, falling back to labels")
	}

	// Label-based discovery — only needs list deployments/sts/ds (no secrets RBAC).
	labelReleases, labelErr := kc.getHelmViaLabels(ctx, namespaces)
	DebugLog.Printf("[helm] label result: %d releases, err=%v", len(labelReleases), labelErr)
	return labelReleases, labelErr
}

// getHelmViaSDK uses the Helm SDK to list releases (requires secrets/configmaps RBAC).
func (kc *KubeCollector) getHelmViaSDK(namespaces []string) ([]HelmRelease, error) {
	var allReleases []HelmRelease
	var lastErr error

	for _, ns := range namespacesOrAll(namespaces) {
		releases, err := kc.listHelmInNamespace(ns)
		if err != nil {
			// Propagate forbidden errors immediately so the caller can fall back.
			if isForbiddenError(err) {
				return nil, err
			}
			lastErr = fmt.Errorf("namespace %q: %w", ns, err)
			continue
		}
		allReleases = append(allReleases, releases...)
	}

	return allReleases, lastErr
}

func (kc *KubeCollector) listHelmInNamespace(namespace string) ([]HelmRelease, error) {
	settings := cli.New()
	settings.KubeContext = kc.contextName
	if kc.kubeconfig != "" {
		settings.KubeConfig = kc.kubeconfig
	}
	settings.SetNamespace(namespace)

	noop := func(format string, v ...interface{}) {}

	var lastErr error
	for _, driver := range helmDrivers {
		actionConfig := new(action.Configuration)
		if err := actionConfig.Init(settings.RESTClientGetter(), namespace, driver, noop); err != nil {
			lastErr = fmt.Errorf("initializing helm (%s driver): %w", driver, err)
			continue
		}

		listAction := action.NewList(actionConfig)
		listAction.All = true
		if namespace == "" {
			listAction.AllNamespaces = true
		}

		results, err := listAction.Run()
		if err != nil {
			lastErr = fmt.Errorf("listing helm releases (%s driver): %w", driver, err)
			if isForbiddenError(err) {
				continue
			}
			return nil, lastErr
		}

		return toHelmReleases(results), nil
	}

	return nil, lastErr
}

// getHelmViaLabels discovers Helm releases by reading labels and annotations
// on workload resources. This only requires permission to list Deployments,
// StatefulSets, and DaemonSets — no secrets access needed.
//
// Helm sets metadata on managed resources via a mix of labels and annotations:
//   - meta.helm.sh/release-name (label or annotation)
//   - meta.helm.sh/release-namespace (label or annotation)
//   - helm.sh/chart (label or annotation, format: "<chart>-<version>")
//   - app.kubernetes.io/version (label or annotation)
//   - app.kubernetes.io/managed-by: Helm (label or annotation)
//   - app.kubernetes.io/instance (label — often equals release name)
func (kc *KubeCollector) getHelmViaLabels(ctx context.Context, namespaces []string) ([]HelmRelease, error) {
	type releaseKey struct {
		name      string
		namespace string
	}
	seen := map[releaseKey]*HelmRelease{}
	var lastErr error

	collect := func(kind, name string, labels, annotations map[string]string, resourceNs string) {
		DebugLog.Printf("[helm-labels] checking %s/%s/%s labels=%v annotations=%v",
			resourceNs, kind, name, labels, annotations)
		key, hr := helmReleaseFromMetadata(labels, annotations, resourceNs)
		if key != nil {
			rk := releaseKey{name: key.name, namespace: key.namespace}
			if _, exists := seen[rk]; !exists {
				DebugLog.Printf("[helm-labels] FOUND release: %s/%s chart=%s version=%s",
					key.namespace, key.name, hr.Chart, hr.Version)
				seen[rk] = hr
			}
		}
	}

	for _, ns := range namespacesOrAll(namespaces) {
		DebugLog.Printf("[helm-labels] listing resources in namespace=%q", ns)

		// Deployments
		deps, err := kc.clientset.AppsV1().Deployments(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			DebugLog.Printf("[helm-labels] error listing deployments: %v", err)
			lastErr = fmt.Errorf("listing deployments for helm discovery: %w", err)
		} else {
			DebugLog.Printf("[helm-labels] found %d deployments", len(deps.Items))
			for _, d := range deps.Items {
				collect("Deployment", d.Name, d.Labels, d.Annotations, d.Namespace)
			}
		}

		// StatefulSets
		stsList, err := kc.clientset.AppsV1().StatefulSets(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			DebugLog.Printf("[helm-labels] error listing statefulsets: %v", err)
			lastErr = fmt.Errorf("listing statefulsets for helm discovery: %w", err)
		} else {
			DebugLog.Printf("[helm-labels] found %d statefulsets", len(stsList.Items))
			for _, s := range stsList.Items {
				collect("StatefulSet", s.Name, s.Labels, s.Annotations, s.Namespace)
			}
		}

		// DaemonSets
		dsList, err := kc.clientset.AppsV1().DaemonSets(ns).List(ctx, metav1.ListOptions{})
		if err != nil {
			DebugLog.Printf("[helm-labels] error listing daemonsets: %v", err)
			lastErr = fmt.Errorf("listing daemonsets for helm discovery: %w", err)
		} else {
			DebugLog.Printf("[helm-labels] found %d daemonsets", len(dsList.Items))
			for _, d := range dsList.Items {
				collect("DaemonSet", d.Name, d.Labels, d.Annotations, d.Namespace)
			}
		}
	}

	releases := make([]HelmRelease, 0, len(seen))
	for _, hr := range seen {
		releases = append(releases, *hr)
	}

	return releases, lastErr
}

type labelKey struct {
	name      string
	namespace string
}

// helmReleaseFromMetadata extracts Helm release info from resource labels and annotations.
// Helm 3 puts meta.helm.sh/* in labels on some charts and annotations on others,
// so we check both. We also support detection via app.kubernetes.io/instance +
// managed-by=Helm, which is the more common pattern in many charts.
func helmReleaseFromMetadata(labels, annotations map[string]string, resourceNs string) (*labelKey, *HelmRelease) {
	// First check: is this resource managed by Helm?
	managedBy := lookupMeta(labels, annotations, "app.kubernetes.io/managed-by")
	isHelm := strings.EqualFold(managedBy, "Helm")

	// Try meta.helm.sh/release-name first (most explicit).
	releaseName := lookupMeta(labels, annotations, "meta.helm.sh/release-name")

	// Fall back to app.kubernetes.io/instance if managed-by is Helm.
	if releaseName == "" && isHelm {
		releaseName = lookupMeta(labels, annotations, "app.kubernetes.io/instance")
	}

	// Also detect via helm.sh/chart label even without release-name.
	chartLabel := lookupMeta(labels, annotations, "helm.sh/chart")
	if releaseName == "" && chartLabel != "" {
		// Use instance label or chart name as release name.
		releaseName = lookupMeta(labels, annotations, "app.kubernetes.io/instance")
		if releaseName == "" {
			chart, _ := parseChartLabel(chartLabel)
			releaseName = chart
		}
	}

	if releaseName == "" {
		return nil, nil
	}

	releaseNs := lookupMeta(labels, annotations, "meta.helm.sh/release-namespace")
	if releaseNs == "" {
		releaseNs = resourceNs
	}

	hr := &HelmRelease{
		Name:      releaseName,
		Namespace: releaseNs,
		Status:    "deployed",
	}

	// Parse chart label: "chart-name-1.2.3"
	if chartLabel != "" {
		chart, version := parseChartLabel(chartLabel)
		hr.Chart = chart
		hr.Version = version
	} else if chartName := lookupMeta(labels, annotations, "app.kubernetes.io/name"); chartName != "" && isHelm {
		hr.Chart = chartName
	}

	if appVersion := lookupMeta(labels, annotations, "app.kubernetes.io/version"); appVersion != "" {
		hr.AppVersion = appVersion
	}

	return &labelKey{name: releaseName, namespace: releaseNs}, hr
}

// lookupMeta checks labels first, then annotations for a given key.
func lookupMeta(labels, annotations map[string]string, key string) string {
	if v := labels[key]; v != "" {
		return v
	}
	return annotations[key]
}

// parseChartLabel splits "chart-name-1.2.3" into ("chart-name", "1.2.3").
// Also handles "chart-name-v1.2.3" → ("chart-name", "v1.2.3").
// The version starts at the last hyphen followed by a digit or 'v' + digit.
func parseChartLabel(label string) (string, string) {
	for i := len(label) - 1; i > 0; i-- {
		if label[i-1] != '-' {
			continue
		}
		// Direct digit: chart-name-1.2.3
		if label[i] >= '0' && label[i] <= '9' {
			return label[:i-1], label[i:]
		}
		// v-prefixed: chart-name-v1.2.3
		if (label[i] == 'v' || label[i] == 'V') && i+1 < len(label) && label[i+1] >= '0' && label[i+1] <= '9' {
			return label[:i-1], label[i:]
		}
	}
	return label, ""
}

func isForbiddenError(err error) bool {
	msg := err.Error()
	return strings.Contains(msg, "forbidden") || strings.Contains(msg, "Forbidden")
}

func toHelmReleases(results []*release.Release) []HelmRelease {
	releases := make([]HelmRelease, 0, len(results))
	for _, r := range results {
		hr := HelmRelease{
			Name:      r.Name,
			Namespace: r.Namespace,
			Status:    string(r.Info.Status),
		}
		if r.Chart != nil && r.Chart.Metadata != nil {
			hr.Chart = r.Chart.Metadata.Name
			hr.Version = r.Chart.Metadata.Version
			hr.AppVersion = r.Chart.Metadata.AppVersion
		}
		if r.Info != nil {
			hr.Updated = r.Info.LastDeployed.Time
		}
		releases = append(releases, hr)
	}
	return releases
}

func namespacesOrAll(namespaces []string) []string {
	if len(namespaces) == 0 {
		return []string{""}
	}
	return namespaces
}
