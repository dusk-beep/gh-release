package ui

import (
	"fmt"
	"strings"

	"charm.land/glamour/v2"

	"gh-release/internal/model"
)

// renderReleaseNotes renders the markdown body of a release to the given
// inner frame width. The rendered output is cleaned up and hard-clipped
// line by line, so it can never overflow the box no matter what the
// markdown contains (long URLs, wide code blocks, …).
func renderReleaseNotes(release model.Release, innerWidth int, stale bool) (string, error) {
	body := release.Body

	if strings.TrimSpace(body) == "" {
		if release.FromTag {
			body = "_No releases published. Showing the latest tag._"
		} else {
			body = "_No release notes._"
		}
	}

	// Glamour applies its own margins around the document, so keep some
	// headroom between the wrap width and the frame; the truncation below
	// is the final safety net.
	wrapWidth := max(20, innerWidth-4)

	renderer, err := glamour.NewTermRenderer(
		glamour.WithStandardStyle("dark"),
		glamour.WithWordWrap(wrapWidth),
		glamour.WithTableWrap(false),
	)
	if err != nil {
		return "", fmt.Errorf("create markdown renderer: %w", err)
	}

	rendered, err := renderer.Render(body)
	if err != nil {
		return "", fmt.Errorf("render release notes: %w", err)
	}

	rendered = strings.Trim(rendered, "\n")

	var lines []string

	for line := range strings.SplitSeq(rendered, "\n") {
		lines = append(
			lines,
			truncate(strings.TrimRight(line, " \t"), innerWidth),
		)
	}

	// Drop trailing empty lines so the scroll percentage stays honest.
	for len(lines) > 0 && strings.TrimSpace(lines[len(lines)-1]) == "" {
		lines = lines[:len(lines)-1]
	}

	if len(lines) == 0 {
		lines = []string{""}
	}

	return releaseMetaLine(release, stale) + "\n\n" + strings.Join(lines, "\n"), nil
}

func releaseMetaLine(release model.Release, stale bool) string {
	parts := []string{
		metaStyle.Render(release.Repository.FullName()),
		releaseStatus(release),
	}

	if stale {
		parts = append(
			parts,
			statusStaleStyle.Render("fetch failed — cached data"),
		)
	}

	if !release.PublishedAt.IsZero() {
		parts = append(
			parts,
			descStyle.Render("published "+formatRelative(release.PublishedAt)),
		)
	}

	return strings.Join(parts, separatorStyle.Render(" • "))
}

func (m Model) releaseNotesFrame(width, height int) string {
	contentHeight := max(1, height-5)
	lines := strings.Split(m.releaseMarkdown, "\n")

	maxScroll := max(0, len(lines)-contentHeight)
	scroll := clampInt(m.releaseScroll, 0, maxScroll)
	end := min(len(lines), scroll+contentHeight)

	f := newFrame(width)

	title := m.currentRelease.Tag
	if title == "" {
		title = "Release"
	}

	if name := m.currentRelease.Name; name != "" && name != title {
		title += " — " + name
	}

	titleRight := ""
	if m.currentStale {
		titleRight = statusStaleStyle.Render("stale")
	}

	scrollInfo := titleRight
	if len(lines) > contentHeight {
		percent := min(
			100,
			(scroll+contentHeight)*100/max(1, len(lines)),
		)

		info := descStyle.Render(fmt.Sprintf("↓ %d%%", percent))
		if titleRight != "" {
			info = titleRight + " " + info
		}

		scrollInfo = info
	}

	f.title(titleStyle.Render(truncate(title, width/2)), scrollInfo)
	f.separator()

	for _, line := range lines[scroll:end] {
		f.line(line)
	}

	f.blank(max(0, contentHeight-(end-scroll)))

	f.footer(
		helpLine(
			keyHint{key: "esc", desc: "back"},
			keyHint{key: "↑↓ j/k", desc: "scroll"},
			keyHint{key: "pgup/pgdn", desc: "page"},
			keyHint{key: "g/G", desc: "top/bottom"},
		),
		descStyle.Render(
			fmt.Sprintf(
				"%d/%d",
				min(scroll+contentHeight, len(lines)),
				len(lines),
			),
		),
	)

	return f.String()
}
