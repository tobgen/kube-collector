package collector

import (
	"context"
	"fmt"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetWorkloads retrieves workload information (Deployments, StatefulSets, DaemonSets).
// Returns partial results and the last error encountered, if any.
func (kc *KubeCollector) GetWorkloads(ctx context.Context, namespaces []string) ([]WorkloadInfo, error) {
	var all []WorkloadInfo
	var lastErr error

	for _, ns := range namespacesOrAll(namespaces) {
		workloads, err := kc.getWorkloadsInNamespace(ctx, ns)
		if err != nil {
			lastErr = fmt.Errorf("namespace %q: %w", ns, err)
			continue
		}
		all = append(all, workloads...)
	}

	return all, lastErr
}

func (kc *KubeCollector) getWorkloadsInNamespace(ctx context.Context, namespace string) ([]WorkloadInfo, error) {
	var workloads []WorkloadInfo

	// Deployments
	deps, err := kc.clientset.AppsV1().Deployments(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing deployments: %w", err)
	}
	for _, d := range deps.Items {
		images := extractImages(d.Spec.Template.Spec.Containers)
		workloads = append(workloads, WorkloadInfo{
			Name:      d.Name,
			Namespace: d.Namespace,
			Kind:      "Deployment",
			Replicas:  ptrVal(d.Spec.Replicas),
			Ready:     d.Status.ReadyReplicas,
			Images:    images,
		})
	}

	// StatefulSets
	sts, err := kc.clientset.AppsV1().StatefulSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing statefulsets: %w", err)
	}
	for _, s := range sts.Items {
		images := extractImages(s.Spec.Template.Spec.Containers)
		workloads = append(workloads, WorkloadInfo{
			Name:      s.Name,
			Namespace: s.Namespace,
			Kind:      "StatefulSet",
			Replicas:  ptrVal(s.Spec.Replicas),
			Ready:     s.Status.ReadyReplicas,
			Images:    images,
		})
	}

	// DaemonSets
	dss, err := kc.clientset.AppsV1().DaemonSets(namespace).List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing daemonsets: %w", err)
	}
	for _, d := range dss.Items {
		images := extractImages(d.Spec.Template.Spec.Containers)
		workloads = append(workloads, WorkloadInfo{
			Name:      d.Name,
			Namespace: d.Namespace,
			Kind:      "DaemonSet",
			Replicas:  d.Status.DesiredNumberScheduled,
			Ready:     d.Status.NumberReady,
			Images:    images,
		})
	}

	return workloads, nil
}

func extractImages(containers []corev1.Container) []string {
	images := make([]string, 0, len(containers))
	for _, c := range containers {
		images = append(images, c.Image)
	}
	return images
}

func ptrVal(p *int32) int32 {
	if p == nil {
		return 0
	}
	return *p
}
