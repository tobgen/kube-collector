package components

import (
	"fmt"
	"sort"
	"strings"

	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
)

var (
	aggHeaderStyle  = lipgloss.NewStyle().Bold(true).Foreground(lipgloss.Color("#7D56F4"))
	aggCellStyle    = lipgloss.NewStyle().Foreground(lipgloss.Color("#CCCCCC"))
	aggMissingStyle = lipgloss.NewStyle().Foreground(lipgloss.Color("#666666"))
	aggErrorStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FF4444"))
	aggMatchStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#44FF44"))
	aggDriftStyle   = lipgloss.NewStyle().Foreground(lipgloss.Color("#FFAA00"))
)

// AggregateTab represents which data to aggregate.
type AggregateTab int

const (
	AggTabHelm AggregateTab = iota
	AggTabNodes
	AggTabWorkloads
)

func (t AggregateTab) String() string {
	switch t {
	case AggTabHelm:
		return "Helm"
	case AggTabNodes:
		return "Nodes"
	case AggTabWorkloads:
		return "Workloads"
	default:
		return ""
	}
}

// AllAggregateTabs returns all aggregate tab values.
var AllAggregateTabs = []AggregateTab{AggTabHelm, AggTabNodes, AggTabWorkloads}

// --- Aggregate Helm ---

func aggHelmClusterW(width int, nClusters int) int {
	nameW := 20
	nsW := 16
	return max(14, (width-nameW-nsW-4)/max(nClusters, 1))
}

// RenderAggregateHelmHeader renders the static header for the aggregate Helm view.
func RenderAggregateHelmHeader(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return ""
	}
	clusters := clusterLabels(results)
	clusterW := aggHelmClusterW(width, len(clusters))

	header := fmt.Sprintf("%-*s %-*s", 20, "RELEASE", 16, "NAMESPACE")
	for _, c := range clusters {
		header += fmt.Sprintf(" %-*s", clusterW, truncate(c, clusterW))
	}
	return aggHeaderStyle.Render(header) + "\n" +
		aggHeaderStyle.Render(strings.Repeat("─", len(header)))
}

// RenderAggregateHelmBody renders the data rows for the aggregate Helm view.
func RenderAggregateHelmBody(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}

	clusters := clusterLabels(results)

	type releaseInfo struct {
		chart   string
		version string
		status  string
	}

	keySet := map[releaseKey]bool{}
	clusterReleases := make([]map[releaseKey]releaseInfo, len(results))

	for i, r := range results {
		m := map[releaseKey]releaseInfo{}
		for _, h := range r.Helm {
			k := releaseKey{namespace: h.Namespace, name: h.Name}
			keySet[k] = true
			m[k] = releaseInfo{chart: h.Chart, version: h.Version, status: h.Status}
		}
		clusterReleases[i] = m
	}

	keys := sortedReleaseKeys(keySet)
	clusterW := aggHelmClusterW(width, len(clusters))

	var lines []string
	for _, k := range keys {
		versions := map[string]bool{}
		for i := range results {
			if info, ok := clusterReleases[i][k]; ok {
				versions[info.version] = true
			}
		}
		allSame := len(versions) == 1

		line := fmt.Sprintf("%-*s %-*s", 20, truncate(k.name, 20), 16, truncate(k.namespace, 16))
		for i := range results {
			if results[i].Error != nil && len(results[i].Helm) == 0 {
				line += " " + aggErrorStyle.Render(fmt.Sprintf("%-*s", clusterW, "err"))
			} else if info, ok := clusterReleases[i][k]; ok {
				cell := info.version
				if cell == "" {
					cell = "—"
				}
				if allSame {
					line += " " + aggMatchStyle.Render(fmt.Sprintf("%-*s", clusterW, truncate(cell, clusterW)))
				} else {
					line += " " + aggDriftStyle.Render(fmt.Sprintf("%-*s", clusterW, truncate(cell, clusterW)))
				}
			} else {
				line += " " + aggMissingStyle.Render(fmt.Sprintf("%-*s", clusterW, "—"))
			}
		}
		lines = append(lines, aggCellStyle.Render(line))
	}

	if len(keys) == 0 {
		return "No Helm releases found across clusters."
	}

	return strings.Join(lines, "\n")
}

// RenderAggregateHelm renders the full aggregate Helm view (header + body).
func RenderAggregateHelm(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}
	return RenderAggregateHelmHeader(results, width) + "\n" + RenderAggregateHelmBody(results, width)
}

// --- Aggregate Nodes ---

func aggNodeClusterW(width int, nClusters int) int {
	return max(20, (width-4)/max(nClusters, 1))
}

// RenderAggregateNodesHeader renders the static header for the aggregate Nodes view.
func RenderAggregateNodesHeader(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return ""
	}
	clusters := clusterLabels(results)
	clusterW := aggNodeClusterW(width, len(clusters))

	header := ""
	for _, c := range clusters {
		header += fmt.Sprintf("%-*s ", clusterW, truncate(c, clusterW))
	}
	return aggHeaderStyle.Render(header) + "\n" +
		aggHeaderStyle.Render(strings.Repeat("─", len(header)))
}

// RenderAggregateNodesBody renders the data rows for the aggregate Nodes view.
func RenderAggregateNodesBody(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}

	clusters := clusterLabels(results)
	clusterW := aggNodeClusterW(width, len(clusters))

	var lines []string

	// Summary row.
	summaryLine := ""
	for _, r := range results {
		if r.Error != nil && len(r.Nodes) == 0 {
			summaryLine += aggErrorStyle.Render(fmt.Sprintf("%-*s ", clusterW, "error"))
			continue
		}
		ready := 0
		for _, n := range r.Nodes {
			if n.Status == "Ready" {
				ready++
			}
		}
		summaryLine += fmt.Sprintf("%-*s ", clusterW, fmt.Sprintf("%d nodes (%d ready)", len(r.Nodes), ready))
	}
	lines = append(lines, aggCellStyle.Render(summaryLine))
	lines = append(lines, "")

	// Detail sub-header.
	detailHeader := ""
	for range clusters {
		detailHeader += fmt.Sprintf("%-*s ", clusterW, "NAME / STATUS / VERSION")
	}
	lines = append(lines, aggHeaderStyle.Render(detailHeader))
	lines = append(lines, aggHeaderStyle.Render(strings.Repeat("─", len(detailHeader))))

	maxNodes := 0
	for _, r := range results {
		if len(r.Nodes) > maxNodes {
			maxNodes = len(r.Nodes)
		}
	}

	for idx := 0; idx < maxNodes; idx++ {
		row := ""
		for _, r := range results {
			if idx < len(r.Nodes) {
				n := r.Nodes[idx]
				cell := fmt.Sprintf("%s %s %s", truncate(n.Name, clusterW-20), n.Status, n.KubeletVersion)
				row += fmt.Sprintf("%-*s ", clusterW, truncate(cell, clusterW))
			} else {
				row += fmt.Sprintf("%-*s ", clusterW, "")
			}
		}
		lines = append(lines, aggCellStyle.Render(row))
	}

	return strings.Join(lines, "\n")
}

// RenderAggregateNodes renders the full aggregate Nodes view (header + body).
func RenderAggregateNodes(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}
	return RenderAggregateNodesHeader(results, width) + "\n" + RenderAggregateNodesBody(results, width)
}

// --- Aggregate Workloads ---

func aggWorkloadClusterW(width int, nClusters int) int {
	nameW := 20
	nsW := 14
	kindW := 12
	return max(14, (width-nameW-nsW-kindW-6)/max(nClusters, 1))
}

// RenderAggregateWorkloadsHeader renders the static header for the aggregate Workloads view.
func RenderAggregateWorkloadsHeader(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return ""
	}
	clusters := clusterLabels(results)
	clusterW := aggWorkloadClusterW(width, len(clusters))

	header := fmt.Sprintf("%-*s %-*s %-*s", 20, "WORKLOAD", 14, "NAMESPACE", 12, "KIND")
	for _, c := range clusters {
		header += fmt.Sprintf(" %-*s", clusterW, truncate(c, clusterW))
	}
	return aggHeaderStyle.Render(header) + "\n" +
		aggHeaderStyle.Render(strings.Repeat("─", len(header)))
}

// RenderAggregateWorkloadsBody renders the data rows for the aggregate Workloads view.
func RenderAggregateWorkloadsBody(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}

	clusters := clusterLabels(results)

	type workloadKey struct {
		namespace string
		name      string
		kind      string
	}

	keySet := map[workloadKey]bool{}
	clusterWorkloads := make([]map[workloadKey]collector.WorkloadInfo, len(results))

	for i, r := range results {
		m := map[workloadKey]collector.WorkloadInfo{}
		for _, w := range r.Workloads {
			k := workloadKey{namespace: w.Namespace, name: w.Name, kind: w.Kind}
			keySet[k] = true
			m[k] = w
		}
		clusterWorkloads[i] = m
	}

	keys := make([]workloadKey, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].namespace != keys[j].namespace {
			return keys[i].namespace < keys[j].namespace
		}
		if keys[i].kind != keys[j].kind {
			return keys[i].kind < keys[j].kind
		}
		return keys[i].name < keys[j].name
	})

	clusterW := aggWorkloadClusterW(width, len(clusters))

	var lines []string
	for _, k := range keys {
		imageSet := map[string]bool{}
		for i := range results {
			if w, ok := clusterWorkloads[i][k]; ok && len(w.Images) > 0 {
				imageSet[w.Images[0]] = true
			}
		}
		allSame := len(imageSet) == 1

		line := fmt.Sprintf("%-*s %-*s %-*s", 20, truncate(k.name, 20), 14, truncate(k.namespace, 14), 12, truncate(k.kind, 12))
		for i := range results {
			if results[i].Error != nil && len(results[i].Workloads) == 0 {
				line += " " + aggErrorStyle.Render(fmt.Sprintf("%-*s", clusterW, "err"))
			} else if w, ok := clusterWorkloads[i][k]; ok {
				cell := fmt.Sprintf("%d/%d", w.Ready, w.Replicas)
				if len(w.Images) > 0 {
					img := w.Images[0]
					if idx := strings.LastIndex(img, ":"); idx != -1 {
						cell = img[idx+1:]
					} else {
						cell = "latest"
					}
				}
				if allSame {
					line += " " + aggMatchStyle.Render(fmt.Sprintf("%-*s", clusterW, truncate(cell, clusterW)))
				} else {
					line += " " + aggDriftStyle.Render(fmt.Sprintf("%-*s", clusterW, truncate(cell, clusterW)))
				}
			} else {
				line += " " + aggMissingStyle.Render(fmt.Sprintf("%-*s", clusterW, "—"))
			}
		}
		lines = append(lines, aggCellStyle.Render(line))
	}

	if len(keys) == 0 {
		return "No workloads found across clusters."
	}

	return strings.Join(lines, "\n")
}

// RenderAggregateWorkloads renders the full aggregate Workloads view (header + body).
func RenderAggregateWorkloads(results []collector.ClusterResult, width int) string {
	if len(results) == 0 {
		return "No cluster data."
	}
	return RenderAggregateWorkloadsHeader(results, width) + "\n" + RenderAggregateWorkloadsBody(results, width)
}

// --- Helpers ---

type releaseKey struct {
	namespace string
	name      string
}

func sortedReleaseKeys(keySet map[releaseKey]bool) []releaseKey {
	keys := make([]releaseKey, 0, len(keySet))
	for k := range keySet {
		keys = append(keys, k)
	}
	sort.Slice(keys, func(i, j int) bool {
		if keys[i].namespace != keys[j].namespace {
			return keys[i].namespace < keys[j].namespace
		}
		return keys[i].name < keys[j].name
	})
	return keys
}

func clusterLabels(results []collector.ClusterResult) []string {
	labels := make([]string, len(results))
	for i, r := range results {
		labels[i] = r.Label
		if labels[i] == "" {
			labels[i] = r.Context
		}
	}
	return labels
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}
