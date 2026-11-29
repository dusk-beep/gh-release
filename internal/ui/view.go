package ui

import (
	"fmt"
	"strings"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
)

func (m Model) View() tea.View {
	if m.showAssets {
		return m.assetView()
	}

	if m.showRelease {
		return m.releaseView()
	}

	width := m.frameWidth()
	height := max(12, m.height)
	tableHeight := max(5, height-6)

	m.table.SetWidth(m.innerWidth())
	m.table.SetHeight(tableHeight)

	f := newFrame(width)
	f.title(m.headerLeft(), m.headerRight())
	f.separator()

	tableView := m.table.View()
	f.block(tableView)
	f.blank(max(0, tableHeight-lipgloss.Height(tableView)))

	f.line(m.statusLine())
	f.footer(m.footerLeft(), "")

	v := tea.NewView(f.String())
	v.AltScreen = true

	return v
}

func (m Model) headerLeft() string {
	return titleStyle.Render("gh-release") +
		"  " +
		metaStyle.Render(repositoriesLabel(len(m.repos)))
}

func (m Model) headerRight() string {
	if m.loading {
		// While fetching, show how old the displayed (cached) data is.
		if !m.cacheTime.IsZero() {
			return metaStyle.Render("cached " + formatRelative(m.cacheTime))
		}

		return ""
	}

	if m.lastRefresh.IsZero() {
		return ""
	}

	return metaStyle.Render("updated " + formatRelative(m.lastRefresh))
}

func (m Model) footerLeft() string {
	return helpLine(
		keyHint{key: "↑↓ j/k", desc: "move"},
		keyHint{key: "enter", desc: "notes"},
		keyHint{key: "d", desc: "assets"},
		keyHint{key: "o", desc: "open"},
		keyHint{key: "r", desc: "refresh"},
		keyHint{key: "q", desc: "quit"},
	)
}

func (m Model) statusLine() string {
	inner := m.innerWidth()

	switch {
	case m.loading:
		done, total := m.fetchProgress()

		return truncate(
			m.spinner.View()+" "+
				fetchingStyle.Render(fmt.Sprintf("fetching %d/%d", done, total)),
			inner,
		)

	case m.status != "":
		return truncate(statusStyle(m.status).Render(m.status), inner)

	default:
		return truncate(m.resultSummary(), inner)
	}
}

func (m Model) resultSummary() string {
	releases, tags, errors, stale := 0, 0, 0, 0

	for _, result := range m.results {
		switch {
		case result.Stale:
			stale++

		case result.Err != nil:
			errors++

		case result.Release.FromTag:
			tags++

		case result.Release.Tag != "":
			releases++
		}
	}

	parts := []string{
		metaStyle.Render(fmt.Sprintf("%d release%s", releases, plural(releases))),
		metaStyle.Render(fmt.Sprintf("%d tag%s", tags, plural(tags))),
	}

	if stale > 0 {
		parts = append(
			parts,
			statusStaleStyle.Render(fmt.Sprintf("%d stale (cached)", stale)),
		)
	}

	if errors > 0 {
		parts = append(
			parts,
			errorStyle.Render(fmt.Sprintf("%d error%s", errors, plural(errors))),
		)
	}

	return strings.Join(parts, separatorStyle.Render(" • "))
}

func (m Model) fetchProgress() (done, total int) {
	total = len(m.results)

	for _, result := range m.results {
		// Cached rows still need a fresh result from the current fetch.
		if result.Cached {
			continue
		}

		if result.Err != nil || result.Release.Tag != "" || result.Release.FromTag {
			done++
		}
	}

	return done, total
}

func statusStyle(s string) lipgloss.Style {
	switch {
	case strings.HasPrefix(s, "Download failed"):
		return errorStyle

	case strings.HasPrefix(s, "Downloaded"):
		return freshStyle

	default:
		return descStyle
	}
}

func repositoriesLabel(n int) string {
	if n == 1 {
		return "1 repository"
	}

	return fmt.Sprintf("%d repositories", n)
}

func plural(n int) string {
	if n == 1 {
		return ""
	}

	return "s"
}

func formatRelative(t time.Time) string {
	d := time.Since(t)

	switch {
	case d < time.Minute:
		return "just now"
	case d < time.Hour:
		return fmt.Sprintf("%dm ago", int(d.Minutes()))
	case d < 24*time.Hour:
		return fmt.Sprintf("%dh ago", int(d.Hours()))
	case d < 30*24*time.Hour:
		return fmt.Sprintf("%dd ago", int(d.Hours()/24))
	default:
		return t.Format("2006-01-02")
	}
}

func (m Model) releaseView() tea.View {
	width := m.frameWidth()
	height := max(10, m.height)

	v := tea.NewView(m.releaseNotesFrame(width, height))
	v.AltScreen = true

	return v
}
