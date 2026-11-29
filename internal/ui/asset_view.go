package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"gh-release/internal/model"
)

var (
	assetNormalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	assetMutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))
)

func (m Model) assetView() tea.View {
	width := m.frameWidth()
	height := max(12, m.height)
	inner := m.innerWidth()

	listHeight := max(1, height-7)

	f := newFrame(width)

	release, ok := m.selectedRelease()
	if !ok {
		f.title(titleStyle.Render("Download assets"), "")
		f.separator()
		f.line(descStyle.Render("No release selected."))
		f.blank(max(0, height-6))
		f.footer(
			helpLine(keyHint{key: "esc", desc: "back"}),
			"",
		)

		v := tea.NewView(f.String())
		v.AltScreen = true

		return v
	}

	cursorInfo := descStyle.Render(
		fmt.Sprintf("%d/%d", m.assetCursor+1, len(release.Assets)),
	)

	f.title(
		titleStyle.Render("Download assets")+"  "+
			metaStyle.Render(release.Tag),
		cursorInfo,
	)
	f.line(
		metaStyle.Render(release.Repository.FullName()) +
			"  " +
			m.assetSummary(release),
	)
	f.separator()

	offset := clampInt(
		m.assetScroll,
		0,
		max(0, len(release.Assets)-listHeight),
	)
	end := min(len(release.Assets), offset+listHeight)

	for i := offset; i < end; i++ {
		f.line(m.assetRow(release.Assets[i], i, inner))
	}

	f.blank(max(0, listHeight-(end-offset)))
	f.line(m.assetStatusLine(inner))
	f.footer(
		helpLine(
			keyHint{key: "↑↓ j/k", desc: "navigate"},
			keyHint{key: "enter", desc: "download"},
			keyHint{key: "esc", desc: "back"},
		),
		"",
	)

	v := tea.NewView(f.String())
	v.AltScreen = true

	return v
}

func (m Model) assetSummary(release model.Release) string {
	total := 0

	for _, asset := range release.Assets {
		total += asset.Size
	}

	if len(release.Assets) == 1 {
		return descStyle.Render("1 asset • " + formatBytes(total))
	}

	return descStyle.Render(
		fmt.Sprintf("%d assets • %s", len(release.Assets), formatBytes(total)),
	)
}

func (m Model) assetRow(asset model.Asset, index, inner int) string {
	size := formatBytes(asset.Size)

	available := max(1, inner-4-lipgloss.Width(size))
	name := truncate(asset.Name, available)

	prefix := "  "
	nameStyled := assetNormalStyle.Render(name)

	if index == m.assetCursor {
		prefix = "› "
		nameStyled = selectedItemStyle.Render(name)
	}

	pad := max(
		1,
		inner-lipgloss.Width(prefix)-lipgloss.Width(name)-lipgloss.Width(size),
	)

	line := prefix + nameStyled +
		strings.Repeat(" ", pad) +
		assetMutedStyle.Render(size)

	if index == m.assetCursor {
		return selectedItemStyle.Width(inner).Render(line)
	}

	return line
}

func (m Model) assetStatusLine(inner int) string {
	switch {
	case m.downloading:
		barWidth := max(10, inner-30)

		bar := progressBar(m.downloaded, m.downloadTotal, barWidth)

		text := formatBytes(m.downloaded)
		if m.downloadTotal > 0 {
			text = fmt.Sprintf(
				"%s / %s (%d%%)",
				formatBytes(m.downloaded),
				formatBytes(m.downloadTotal),
				m.downloaded*100/m.downloadTotal,
			)
		}

		return truncate(" "+bar+" "+descStyle.Render(text), inner)

	case m.status != "":
		return truncate(statusStyle(m.status).Render(m.status), inner)

	default:
		return ""
	}
}

func (m Model) selectedRelease() (model.Release, bool) {
	if m.selectedIndex < 0 || m.selectedIndex >= len(m.results) {
		return model.Release{}, false
	}

	result := m.results[m.selectedIndex]
	if result.Err != nil {
		return model.Release{}, false
	}

	return result.Release, true
}

func formatBytes(size int) string {
	const unit = 1024

	if size < unit {
		return fmt.Sprintf("%d B", size)
	}

	div, exp := int64(unit), 0

	for n := size / unit; n >= unit; n /= unit {
		div *= unit
		exp++
	}

	return fmt.Sprintf("%.1f %ciB",
		float64(size)/float64(div),
		"KMGTPE"[exp],
	)
}
