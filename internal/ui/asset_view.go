package ui

import (
	"fmt"
	"strings"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"

	"gh-release/internal/model"
)

var (
	assetSelectedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("212")).
				Bold(true)

	assetNormalStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("252"))

	assetMutedStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	assetBorderStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("240"))
)

func (m Model) assetView() tea.View {
	width := max(60, m.width)
	height := max(10, m.height)

	release, ok := m.selectedRelease()
	if !ok {
		v := tea.NewView("No release selected")
		v.AltScreen = true
		return v
	}

	var b strings.Builder

	innerWidth := width - 4

	// Top border.
	b.WriteString(assetBorderStyle.Render("╭" + strings.Repeat("─", width-2) + "╮"))
	b.WriteString("\n")

	// Header.
	header := titleStyle.Render("Download assets") +
		"  " +
		metaStyle.Render(release.Tag)

	b.WriteString("│ ")
	b.WriteString(header)
	b.WriteString(strings.Repeat(" ", max(0, innerWidth-lipgloss.Width(header))))
	b.WriteString(" │\n")

	// Separator.
	b.WriteString("│ ")
	b.WriteString(assetBorderStyle.Render(strings.Repeat("─", innerWidth)))
	b.WriteString(" │\n")

	// Repository.
	repository := metaStyle.Render(release.Repository.FullName())
	b.WriteString("│ ")
	b.WriteString(repository)
	b.WriteString(strings.Repeat(" ", max(0, innerWidth-lipgloss.Width(repository))))
	b.WriteString(" │\n")

	// Asset count.
	count := metaStyle.Render(fmt.Sprintf("%d assets available", len(release.Assets)))
	b.WriteString("│ ")
	b.WriteString(count)
	b.WriteString(strings.Repeat(" ", max(0, innerWidth-lipgloss.Width(count))))
	b.WriteString(" │\n")

	b.WriteString("│ ")
	b.WriteString(assetBorderStyle.Render(strings.Repeat("─", innerWidth)))
	b.WriteString(" │\n")

	// Asset list.
	for i, asset := range release.Assets {
		if i >= height-10 {
			break
		}

		prefix := "  "
		style := assetNormalStyle

		if i == m.assetCursor {
			prefix = "› "
			style = assetSelectedStyle
		}

		name := asset.Name
		size := formatBytes(asset.Size)

		availableWidth := max(1, innerWidth-4-lipgloss.Width(size))
		name = truncate(name, availableWidth)

		line := prefix + style.Render(name)

		padding := innerWidth - lipgloss.Width(line) - lipgloss.Width(size)
		if padding < 1 {
			padding = 1
		}

		line += strings.Repeat(" ", padding)
		line += assetMutedStyle.Render(size)

		b.WriteString("│ ")
		b.WriteString(line)
		b.WriteString(strings.Repeat(" ", max(0, innerWidth-lipgloss.Width(line))))
		b.WriteString(" │\n")
	}

	// Fill remaining space.
	usedLines := 6 + min(len(release.Assets), height-10) + 2
	for i := usedLines; i < height-2; i++ {
		b.WriteString("│ ")
		b.WriteString(strings.Repeat(" ", innerWidth))
		b.WriteString(" │\n")
	}

	if m.downloading {
		b.WriteString("│ ")

		progress := fmt.Sprintf(
			"Downloading: %s",
			formatBytes(m.downloaded),
		)

		if m.downloadTotal > 0 {
			progress += fmt.Sprintf(
				" / %s (%.1f%%)",
				formatBytes(m.downloadTotal),
				float64(m.downloaded)/float64(m.downloadTotal)*100,
			)
		}

		b.WriteString(progress)

		b.WriteString(strings.Repeat(
			" ",
			max(0, innerWidth-lipgloss.Width(progress)),
		))

		b.WriteString(" │\n")
	}

	// Footer.
	footer := footerStyle.Render("↑/↓ navigate  •  enter download  •  esc back")

	b.WriteString("│ ")
	b.WriteString(footer)
	b.WriteString(strings.Repeat(" ", max(0, innerWidth-lipgloss.Width(footer))))
	b.WriteString(" │\n")

	b.WriteString(assetBorderStyle.Render("╰" + strings.Repeat("─", width-2) + "╯"))

	v := tea.NewView(b.String())
	v.AltScreen = true

	return v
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

func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}

	if lipgloss.Width(s) <= width {
		return s
	}

	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}
