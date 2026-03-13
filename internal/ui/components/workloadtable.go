package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
)

var (
	workloadHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	workloadCellStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
)

// RenderWorkloadHeader renders the static header for the workloads table.
func RenderWorkloadHeader() string {
	nameW := 28
	nsW := 18
	kindW := 14
	readyW := 10
	imageW := 40

	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s",
		nameW, "NAME", nsW, "NAMESPACE", kindW, "KIND", readyW, "READY", imageW, "IMAGE")

	return workloadHeaderStyle.Render(header) + "\n" +
		workloadHeaderStyle.Render(strings.Repeat("─", nameW+nsW+kindW+readyW+imageW+4))
}

// RenderWorkloadBody renders just the data rows for the workloads table.
func RenderWorkloadBody(workloads []collector.WorkloadInfo, width int) string {
	if len(workloads) == 0 {
		return "No workloads found."
	}

	nameW := 28
	nsW := 18
	kindW := 14
	readyW := 10
	imageW := 40

	var lines []string
	for _, w := range workloads {
		ready := fmt.Sprintf("%d/%d", w.Ready, w.Replicas)
		image := ""
		if len(w.Images) > 0 {
			image = w.Images[0]
			if len(w.Images) > 1 {
				image += fmt.Sprintf(" +%d", len(w.Images)-1)
			}
		}
		line := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s",
			nameW, truncate(w.Name, nameW),
			nsW, truncate(w.Namespace, nsW),
			kindW, truncate(w.Kind, kindW),
			readyW, ready,
			imageW, truncate(image, imageW))
		lines = append(lines, workloadCellStyle.Render(line))
	}

	return strings.Join(lines, "\n")
}

// RenderWorkloadTable renders the full workloads table (header + body).
func RenderWorkloadTable(workloads []collector.WorkloadInfo, width int) string {
	if len(workloads) == 0 {
		return "No workloads found."
	}
	return RenderWorkloadHeader() + "\n" + RenderWorkloadBody(workloads, width)
}
