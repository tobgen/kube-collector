package ui

import (
	"strings"

	tea "github.com/charmbracelet/bubbletea"
	"github.com/tobgen/kube-collector/internal/ui/components"
)

// sanitizeError strips potentially sensitive details (URLs, tokens, certs)
// from Kubernetes API errors before displaying them in the TUI.
func sanitizeError(err error) string {
	msg := err.Error()
	// Strip anything that looks like a URL with host:port (API server addresses).
	for _, prefix := range []string{"https://", "http://"} {
		for {
			idx := strings.Index(msg, prefix)
			if idx == -1 {
				break
			}
			end := idx + len(prefix)
			for end < len(msg) && msg[end] != ' ' && msg[end] != ':' && msg[end] != '/' {
				end++
			}
			// Also consume port and path segments.
			for end < len(msg) && msg[end] != ' ' && msg[end] != '"' && msg[end] != '\'' {
				end++
			}
			msg = msg[:idx] + "<server>" + msg[end:]
		}
	}
	// Truncate overly long error messages.
	if len(msg) > 200 {
		msg = msg[:200] + "..."
	}
	return msg
}

// Update handles messages and key events.
func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tea.WindowSizeMsg:
		m.width = msg.Width
		m.height = msg.Height
		m.syncViewportSize()
		m.updateViewportContent()
		return m, nil

	case ResultsMsg:
		m.results = msg.Results
		m.loading = false
		m.selectedCluster = clamp(m.selectedCluster, 0, max(len(m.results)-1, 0))
		m.syncViewportSize()
		m.updateViewportContent()
		return m, nil

	case ErrorMsg:
		m.err = msg.Err
		m.loading = false
		return m, nil

	case tea.KeyMsg:
		switch msg.String() {
		case "q", "ctrl+c":
			return m, tea.Quit

		case "a":
			m.aggregateMode = !m.aggregateMode
			m.syncViewportSize()
			m.updateViewportContent()
			m.viewport.GotoTop()
			return m, nil

		case "k":
			if !m.aggregateMode && len(m.results) > 0 {
				m.selectedCluster = max(m.selectedCluster-1, 0)
				m.updateViewportContent()
				m.viewport.GotoTop()
			}
			return m, nil

		case "j":
			if !m.aggregateMode && len(m.results) > 0 {
				m.selectedCluster = min(m.selectedCluster+1, len(m.results)-1)
				m.updateViewportContent()
				m.viewport.GotoTop()
			}
			return m, nil

		case "tab", "right", "l":
			if m.aggregateMode {
				m.aggregateTab = (m.aggregateTab + 1) % len(components.AllAggregateTabs)
			} else {
				m.activeTab = Tab((int(m.activeTab) + 1) % len(allTabs))
			}
			m.updateViewportContent()
			m.viewport.GotoTop()
			return m, nil

		case "shift+tab", "left", "h":
			if m.aggregateMode {
				t := m.aggregateTab - 1
				if t < 0 {
					t = len(components.AllAggregateTabs) - 1
				}
				m.aggregateTab = t
			} else {
				t := int(m.activeTab) - 1
				if t < 0 {
					t = len(allTabs) - 1
				}
				m.activeTab = Tab(t)
			}
			m.updateViewportContent()
			m.viewport.GotoTop()
			return m, nil

		case "r":
			m.loading = true
			return m, tea.Batch(m.spinner.Tick, m.fetchData())

		// Scroll keys — forward to viewport.
		case "up", "down", "pgup", "pgdown", "home", "end":
			if m.aggregateMode || m.activeTab != TabOverview {
				var cmd tea.Cmd
				m.viewport, cmd = m.viewport.Update(msg)
				return m, cmd
			}
			// In per-cluster Overview tab, up/down switch clusters.
			if msg.String() == "up" && len(m.results) > 0 {
				m.selectedCluster = max(m.selectedCluster-1, 0)
				m.updateViewportContent()
				m.viewport.GotoTop()
			} else if msg.String() == "down" && len(m.results) > 0 {
				m.selectedCluster = min(m.selectedCluster+1, len(m.results)-1)
				m.updateViewportContent()
				m.viewport.GotoTop()
			}
			return m, nil
		}
	}

	// Update spinner.
	if m.loading {
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		return m, cmd
	}

	return m, nil
}

// updateViewportContent renders the current table/content and sets it on the viewport.
func (m *Model) updateViewportContent() {
	m.viewport.SetContent(m.renderContentForViewport())
}

// renderStaticHeader returns the fixed header lines (column names + separator)
// that should not scroll. Returns "" when there's no table header.
func (m *Model) renderStaticHeader() string {
	w := m.viewportWidth()

	if m.aggregateMode {
		if len(m.results) == 0 {
			return ""
		}
		switch components.AggregateTab(m.aggregateTab) {
		case components.AggTabHelm:
			return components.RenderAggregateHelmHeader(m.results, w)
		case components.AggTabNodes:
			return components.RenderAggregateNodesHeader(m.results, w)
		case components.AggTabWorkloads:
			return components.RenderAggregateWorkloadsHeader(m.results, w)
		}
		return ""
	}

	r := m.selectedResult()
	if r == nil || (r.Error != nil && r.Info == nil) {
		return ""
	}

	switch m.activeTab {
	case TabHelm:
		if len(r.Helm) == 0 {
			return ""
		}
		return components.RenderHelmHeader()
	case TabNodes:
		if len(r.Nodes) == 0 {
			return ""
		}
		return components.RenderNodeHeader()
	case TabWorkloads:
		if len(r.Workloads) == 0 {
			return ""
		}
		return components.RenderWorkloadHeader()
	}
	return ""
}

// renderContentForViewport produces the scrollable body content (data rows only).
func (m *Model) renderContentForViewport() string {
	w := m.viewportWidth()

	if m.aggregateMode {
		if m.loading && len(m.results) == 0 {
			return spinnerStyle.Render(m.spinner.View() + " Fetching cluster data...")
		}
		switch components.AggregateTab(m.aggregateTab) {
		case components.AggTabHelm:
			return components.RenderAggregateHelmBody(m.results, w)
		case components.AggTabNodes:
			return components.RenderAggregateNodesBody(m.results, w)
		case components.AggTabWorkloads:
			return components.RenderAggregateWorkloadsBody(m.results, w)
		}
		return ""
	}

	r := m.selectedResult()
	if r == nil {
		if m.loading {
			return spinnerStyle.Render(m.spinner.View() + " Fetching cluster data...")
		}
		return "No clusters available."
	}
	if r.Error != nil && r.Info == nil {
		return errorItemStyle.Render("Error: " + sanitizeError(r.Error))
	}

	switch m.activeTab {
	case TabOverview:
		return components.RenderOverview(r.Info, r.Nodes, r.Helm, r.Workloads, r.Error)
	case TabHelm:
		return components.RenderHelmBody(r.Helm, w)
	case TabNodes:
		return components.RenderNodeBody(r.Nodes, w)
	case TabWorkloads:
		return components.RenderWorkloadBody(r.Workloads, w)
	}
	return ""
}
