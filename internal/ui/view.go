package ui

import (
	"fmt"
	"strings"

	"github.com/charmbracelet/lipgloss"
)

// View renders the full TUI.
func (m Model) View() string {
	if m.width == 0 {
		return "Initializing..."
	}

	if m.err != nil {
		return fmt.Sprintf("Error: %v\n\nPress q to quit.", m.err)
	}

	var content string

	if m.aggregateMode {
		content = m.renderAggregate()
	} else {
		sidebar := m.renderSidebar()
		main := m.renderMain()
		content = lipgloss.JoinHorizontal(lipgloss.Top, sidebar, main)
	}

	status := m.renderStatusBar()

	return lipgloss.JoinVertical(lipgloss.Left, content, status)
}

func (m Model) renderSidebar() string {
	sw := m.sidebarWidth()
	h := m.contentHeight()

	title := titleStyle.Render("Clusters")
	var items []string
	items = append(items, title)

	if m.loading && len(m.results) == 0 {
		items = append(items, spinnerStyle.Render(m.spinner.View()+" Loading..."))
	}

	for i, r := range m.results {
		label := r.Label
		if label == "" {
			label = r.Context
		}
		var line string
		if r.Error != nil {
			line = fmt.Sprintf("✗ %s", label)
			if i == m.selectedCluster {
				line = selectedItemStyle.Render(line)
			} else {
				line = errorItemStyle.Render(line)
			}
		} else if i == m.selectedCluster {
			line = selectedItemStyle.Render(fmt.Sprintf("▸ %s", label))
		} else {
			line = normalItemStyle.Render(fmt.Sprintf("  %s", label))
		}
		items = append(items, line)
	}

	body := strings.Join(items, "\n")
	return sidebarStyle.Width(sw).Height(h).Render(body)
}

func (m Model) renderMain() string {
	w := m.mainWidth()
	h := m.contentHeight()

	tabBar := tabBarView(m.activeTab, w)

	// Static header (column names + separator) — does not scroll.
	header := m.renderStaticHeader()

	// The viewport is the scrollable area (data rows only).
	vpView := m.viewport.View()

	// Scroll indicator.
	scrollInfo := m.scrollIndicator()

	var body string
	if header != "" {
		body = lipgloss.JoinVertical(lipgloss.Left, tabBar, "", header, vpView, scrollInfo)
	} else {
		body = lipgloss.JoinVertical(lipgloss.Left, tabBar, "", vpView, scrollInfo)
	}
	return mainPanelStyle.Width(w).Height(h).Render(body)
}

func (m Model) renderAggregate() string {
	w := m.fullWidth()
	h := m.contentHeight()

	tabBar := aggregateTabBarView(m.aggregateTab, w)
	title := titleStyle.Render("Aggregate View")

	header := m.renderStaticHeader()
	vpView := m.viewport.View()
	scrollInfo := m.scrollIndicator()

	var content string
	if header != "" {
		content = lipgloss.JoinVertical(lipgloss.Left, title, tabBar, "", header, vpView, scrollInfo)
	} else {
		content = lipgloss.JoinVertical(lipgloss.Left, title, tabBar, "", vpView, scrollInfo)
	}
	return mainPanelStyle.Width(w).Height(h).Render(content)
}

func (m Model) scrollIndicator() string {
	pct := m.viewport.ScrollPercent()
	if m.viewport.TotalLineCount() <= m.viewport.Height {
		return ""
	}
	return mutedStyle.Render(fmt.Sprintf("  %d/%d (%.0f%%)",
		m.viewport.YOffset+1, m.viewport.TotalLineCount(), pct*100))
}

func (m Model) renderStatusBar() string {
	w := m.width - 4

	left := ""
	if m.loading {
		left = spinnerStyle.Render(m.spinner.View() + " Fetching...")
	} else {
		errCount := 0
		for _, r := range m.results {
			if r.Error != nil {
				errCount++
			}
		}
		total := len(m.results)
		ok := total - errCount
		left = fmt.Sprintf("Fetched %d/%d clusters", ok, total)
		if errCount > 0 {
			left += errorItemStyle.Render(fmt.Sprintf(" (%d errors)", errCount))
		}
	}
	left = mutedStyle.Render("v"+m.version) + "  " + left

	var right string
	if m.aggregateMode {
		right = "↑↓=scroll  tab=section  a=per-cluster  r=refresh  q=quit"
	} else {
		right = "j/k=cluster  ↑↓=scroll  tab=section  a=aggregate  r=refresh  q=quit"
	}
	gap := w - lipgloss.Width(left) - lipgloss.Width(right)
	if gap < 1 {
		gap = 1
	}
	bar := left + strings.Repeat(" ", gap) + right

	return statusBarStyle.Width(w).Render(bar)
}
