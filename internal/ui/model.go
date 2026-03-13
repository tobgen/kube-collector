package ui

import (
	"context"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/viewport"
	tea "github.com/charmbracelet/bubbletea"
	"github.com/charmbracelet/lipgloss"
	"github.com/tobgen/kube-collector/internal/collector"
	"github.com/tobgen/kube-collector/internal/config"
	"github.com/tobgen/kube-collector/internal/ui/components"
)

// Model is the top-level bubbletea model.
type Model struct {
	cfg     *config.Config
	orch    *collector.Orchestrator
	results []collector.ClusterResult

	selectedCluster int
	activeTab       Tab

	aggregateMode bool
	aggregateTab  int

	viewport viewport.Model

	loading bool
	spinner spinner.Model
	err     error

	width   int
	height  int
	version string
}

// NewModel creates a new TUI model.
func NewModel(cfg *config.Config, orch *collector.Orchestrator, version string) Model {
	s := spinner.New()
	s.Spinner = spinner.Dot
	s.Style = spinnerStyle

	vp := viewport.New(80, 20)
	vp.Style = lipgloss.NewStyle()

	return Model{
		cfg:      cfg,
		orch:     orch,
		loading:  true,
		spinner:  s,
		viewport: vp,
		version:  version,
	}
}

// Init starts the initial data fetch.
func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		m.fetchData(),
	)
}

func (m Model) fetchData() tea.Cmd {
	return func() tea.Msg {
		ctx := context.Background()
		results := m.orch.CollectAll(ctx, m.cfg.Resolved)
		return ResultsMsg{Results: results}
	}
}

func (m Model) sidebarWidth() int {
	return 26
}

func (m Model) mainWidth() int {
	w := m.width - m.sidebarWidth() - 4 // borders + padding
	if w < 20 {
		w = 20
	}
	return w
}

func (m Model) contentHeight() int {
	h := m.height - 6 // status bar + borders
	if h < 5 {
		h = 5
	}
	return h
}

// viewportHeight returns the height available for the scrollable content
// inside the main panel (excluding tab bar, padding, borders, static header).
func (m Model) viewportHeight() int {
	// contentHeight is the outer panel height.
	// Subtract: tab bar (1) + blank line (1) + panel padding (2 top+bottom) + scroll indicator (1).
	h := m.contentHeight() - 5

	// Account for static header lines (header + separator = 2 lines).
	if m.hasStaticHeader() {
		h -= 2
	}

	// Aggregate mode has an extra title line.
	if m.aggregateMode {
		h -= 1
	}

	if h < 3 {
		h = 3
	}
	return h
}

// hasStaticHeader returns true if the current view has a fixed table header.
func (m Model) hasStaticHeader() bool {
	if m.aggregateMode {
		return len(m.results) > 0
	}
	r := m.selectedResult()
	if r == nil || (r.Error != nil && r.Info == nil) {
		return false
	}
	switch m.activeTab {
	case TabHelm:
		return len(r.Helm) > 0
	case TabNodes:
		return len(r.Nodes) > 0
	case TabWorkloads:
		return len(r.Workloads) > 0
	}
	return false
}

// viewportWidth returns the width available for scrollable content.
func (m Model) viewportWidth() int {
	if m.aggregateMode {
		w := m.fullWidth() - 2 // panel padding
		if w < 20 {
			w = 20
		}
		return w
	}
	w := m.mainWidth() - 2 // panel padding
	if w < 20 {
		w = 20
	}
	return w
}

func min(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func max(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clamp(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

// selectedResult returns the currently selected cluster result, if any.
func (m Model) selectedResult() *collector.ClusterResult {
	if len(m.results) == 0 || m.selectedCluster >= len(m.results) {
		return nil
	}
	return &m.results[m.selectedCluster]
}

func tabBarView(active Tab, width int) string {
	var tabs []string
	for _, t := range allTabs {
		if t == active {
			tabs = append(tabs, activeTabStyle.Render(t.String()))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(t.String()))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func aggregateTabBarView(active int, width int) string {
	var tabs []string
	for i, t := range components.AllAggregateTabs {
		if i == active {
			tabs = append(tabs, activeTabStyle.Render(t.String()))
		} else {
			tabs = append(tabs, inactiveTabStyle.Render(t.String()))
		}
	}
	return lipgloss.JoinHorizontal(lipgloss.Top, tabs...)
}

func (m Model) fullWidth() int {
	w := m.width - 4
	if w < 20 {
		w = 20
	}
	return w
}

// syncViewportSize updates the viewport dimensions to match the current layout.
func (m *Model) syncViewportSize() {
	m.viewport.Width = m.viewportWidth()
	m.viewport.Height = m.viewportHeight()
}
