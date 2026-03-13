package collector

import (
	"context"
	"fmt"
	"time"

	corev1 "k8s.io/api/core/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// GetNodes retrieves information about all nodes in the cluster.
func (kc *KubeCollector) GetNodes(ctx context.Context) ([]NodeInfo, error) {
	nodeList, err := kc.clientset.CoreV1().Nodes().List(ctx, metav1.ListOptions{})
	if err != nil {
		return nil, fmt.Errorf("listing nodes: %w", err)
	}

	nodes := make([]NodeInfo, 0, len(nodeList.Items))
	for _, n := range nodeList.Items {
		nodes = append(nodes, nodeInfoFrom(n))
	}
	return nodes, nil
}

func nodeInfoFrom(n corev1.Node) NodeInfo {
	status := "NotReady"
	for _, c := range n.Status.Conditions {
		if c.Type == corev1.NodeReady && c.Status == corev1.ConditionTrue {
			status = "Ready"
			break
		}
	}

	roles := ""
	for label := range n.Labels {
		if label == "node-role.kubernetes.io/master" || label == "node-role.kubernetes.io/control-plane" {
			if roles != "" {
				roles += ","
			}
			roles += "control-plane"
		}
	}
	if roles == "" {
		roles = "worker"
	}

	age := time.Since(n.CreationTimestamp.Time)

	return NodeInfo{
		Name:             n.Name,
		Status:           status,
		Roles:            roles,
		KubeletVersion:   n.Status.NodeInfo.KubeletVersion,
		ContainerRuntime: n.Status.NodeInfo.ContainerRuntimeVersion,
		OS:               n.Status.NodeInfo.OperatingSystem,
		Arch:             n.Status.NodeInfo.Architecture,
		CPU:              n.Status.Capacity.Cpu().String(),
		Memory:           formatMemory(n.Status.Capacity.Memory().Value()),
		Age:              age,
	}
}

func formatMemory(bytes int64) string {
	gb := float64(bytes) / (1024 * 1024 * 1024)
	if gb >= 1 {
		return fmt.Sprintf("%.1fGi", gb)
	}
	mb := float64(bytes) / (1024 * 1024)
	return fmt.Sprintf("%.0fMi", mb)
}
