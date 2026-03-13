package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
)

var (
	overviewLabelStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4")).Width(20)
	overviewValueStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
	overviewErrorStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4444"))
)

// RenderOverview renders the overview tab for a cluster.
func RenderOverview(info *collector.ClusterInfo, nodes []collector.NodeInfo, helm []collector.HelmRelease, workloads []collector.WorkloadInfo, clusterErr error) string {
	var lines []string

	lines = append(lines, lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#FFFFFF")).Render("Cluster Overview"))
	lines = append(lines, "")

	if info != nil {
		lines = append(lines, row("Version:", info.GitVersion))
		lines = append(lines, row("Platform:", info.Platform))
	} else {
		lines = append(lines, row("Version:", "unavailable"))
	}

	lines = append(lines, "")

	readyNodes := 0
	for _, n := range nodes {
		if n.Status == "Ready" {
			readyNodes++
		}
	}
	lines = append(lines, row("Nodes:", fmt.Sprintf("%d total, %d ready", len(nodes), readyNodes)))

	lines = append(lines, row("Helm Releases:", fmt.Sprintf("%d", len(helm))))

	deployments := 0
	statefulsets := 0
	daemonsets := 0
	for _, w := range workloads {
		switch w.Kind {
		case "Deployment":
			deployments++
		case "StatefulSet":
			statefulsets++
		case "DaemonSet":
			daemonsets++
		}
	}
	lines = append(lines, row("Workloads:", fmt.Sprintf("%d deploy, %d sts, %d ds", deployments, statefulsets, daemonsets)))

	if clusterErr != nil {
		lines = append(lines, "")
		errMsg := clusterErr.Error()
		if len(errMsg) > 200 {
			errMsg = errMsg[:200] + "..."
		}
		lines = append(lines, overviewErrorStyle.Render(fmt.Sprintf("⚠ Partial error: %s", errMsg)))
	}

	return strings.Join(lines, "\n")
}

func row(label, value string) string {
	return overviewLabelStyle.Render(label) + " " + overviewValueStyle.Render(value)
}
