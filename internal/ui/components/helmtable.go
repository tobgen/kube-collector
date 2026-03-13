package components

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
)

var (
	helmHeaderStyle = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	helmCellStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
)

// RenderHelmHeader renders the static header for the Helm table.
func RenderHelmHeader() string {
	nameW := 24
	nsW := 18
	chartW := 20
	verW := 12
	statusW := 12

	header := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s",
		nameW, "NAME", nsW, "NAMESPACE", chartW, "CHART", verW, "VERSION", statusW, "STATUS")

	return helmHeaderStyle.Render(header) + "\n" +
		helmHeaderStyle.Render(strings.Repeat("─", nameW+nsW+chartW+verW+statusW+4))
}

// RenderHelmBody renders just the data rows for the Helm table.
func RenderHelmBody(releases []collector.HelmRelease, width int) string {
	if len(releases) == 0 {
		return "No Helm releases found."
	}

	nameW := 24
	nsW := 18
	chartW := 20
	verW := 12
	statusW := 12

	var lines []string
	for _, r := range releases {
		line := fmt.Sprintf("%-*s %-*s %-*s %-*s %-*s",
			nameW, truncate(r.Name, nameW),
			nsW, truncate(r.Namespace, nsW),
			chartW, truncate(r.Chart, chartW),
			verW, truncate(r.Version, verW),
			statusW, truncate(r.Status, statusW))
		lines = append(lines, helmCellStyle.Render(line))
	}

	return strings.Join(lines, "\n")
}

// RenderHelmTable renders the full Helm table (header + body).
func RenderHelmTable(releases []collector.HelmRelease, width int) string {
	if len(releases) == 0 {
		return "No Helm releases found."
	}
	return RenderHelmHeader() + "\n" + RenderHelmBody(releases, width)
}

func truncate(s string, maxLen int) string {
	if len(s) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return s[:maxLen]
	}
	return s[:maxLen-3] + "..."
}
