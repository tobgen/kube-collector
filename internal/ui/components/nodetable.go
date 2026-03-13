package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
)

var (
	nodeHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	nodeCellStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
	nodeReadyStyle  = lipgloss.NewStyle().Foreground(lipgloss.Color("#44FF44"))
	nodeNotReady    = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4444"))
)

// RenderNodeHeader renders the static header for the node table.
func RenderNodeHeader() string {
	nameW := 28
	statusW := 10
	roleW := 16
	versionW := 16
	cpuW := 6
	memW := 10

	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s %-*s",
		nameW, "NAME", statusW, "STATUS", roleW, "ROLES", versionW, "VERSION", cpuW, "CPU", memW, "MEMORY")

	return nodeHeaderStyle.Render(header) + "\n" +
		nodeHeaderStyle.Render(strings.Repeat("─", nameW+statusW+roleW+versionW+cpuW+memW+5))
}

// RenderNodeBody renders just the data rows for the node table.
func RenderNodeBody(nodes []collector.NodeInfo, width int) string {
	if len(nodes) == 0 {
		return "No nodes found."
	}

	nameW := 28
	statusW := 10
	roleW := 16
	versionW := 16
	cpuW := 6
	memW := 10

	var lines []string
	for _, n := range nodes {
		statusStr := n.Status
		if n.Status == "Ready" {
			statusStr = nodeReadyStyle.Render(n.Status)
		} else {
			statusStr = nodeNotReady.Render(n.Status)
		}

		line := fmt.Sprintf("%-*s %s%-*s %-*s %-*s %-*s %-*s",
			nameW, truncate(n.Name, nameW),
			statusStr, statusW-len(n.Status), "",
			roleW, truncate(n.Roles, roleW),
			versionW, truncate(n.KubeletVersion, versionW),
			cpuW, n.CPU,
			memW, n.Memory)
		lines = append(lines, nodeCellStyle.Render(line))
	}

	return strings.Join(lines, "\n")
}

// RenderNodeTable renders the full node table (header + body).
func RenderNodeTable(nodes []collector.NodeInfo, width int) string {
	if len(nodes) == 0 {
		return "No nodes found."
	}
	return RenderNodeHeader() + "\n" + RenderNodeBody(nodes, width)
}
