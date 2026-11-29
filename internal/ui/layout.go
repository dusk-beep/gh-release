package ui

import (
	"strings"

	"charm.land/lipgloss/v2"
)

// frame renders a rounded, bordered box one line at a time. It is the single
// source of truth for padding and truncation, so content can never push the
// right border out of alignment or overflow the terminal width.
type frame struct {
	b      strings.Builder
	width  int
	inner  int
	border lipgloss.Style
}

func newFrame(width int) *frame {
	width = max(8, width)

	f := &frame{
		width:  width,
		inner:  width - 4,
		border: boxBorderStyle,
	}

	f.b.WriteString(
		f.border.Render("╭"+strings.Repeat("─", width-2)+"╮") + "\n",
	)

	return f
}

// title writes a header line with a left-aligned and a right-aligned part.
func (f *frame) title(left, right string) {
	f.splitLine(left, right)
}

// footer writes a footer line with a left-aligned and a right-aligned part.
func (f *frame) footer(left, right string) {
	f.splitLine(left, right)
}

func (f *frame) splitLine(left, right string) {
	gap := f.inner - lipgloss.Width(left) - lipgloss.Width(right)

	if gap < 2 {
		// Not enough room for both parts: keep the left side only.
		f.line(left)

		return
	}

	f.line(left + strings.Repeat(" ", gap) + right)
}

func (f *frame) separator() {
	f.line(f.border.Render(strings.Repeat("─", f.inner)))
}

// line writes a single content row. Lines wider than the frame are
// truncated (ANSI-aware) so they can never break the border.
func (f *frame) line(s string) {
	if lipgloss.Width(s) > f.inner {
		s = truncate(s, f.inner)
	}

	f.b.WriteString(f.border.Render("│") + " " + s)
	f.b.WriteString(strings.Repeat(" ", max(0, f.inner-lipgloss.Width(s))))
	f.b.WriteString(" " + f.border.Render("│") + "\n")
}

// block writes a multi-line chunk of pre-rendered content, such as the table
// or the release notes.
func (f *frame) block(s string) {
	for line := range strings.SplitSeq(s, "\n") {
		f.line(line)
	}
}

func (f *frame) blank(n int) {
	for range n {
		f.line("")
	}
}

func (f *frame) String() string {
	f.b.WriteString(
		f.border.Render("╰" + strings.Repeat("─", f.width-2) + "╯"),
	)

	return f.b.String()
}

// truncate cuts a string to the given display width, preserving ANSI styles.
func truncate(s string, width int) string {
	if width <= 0 {
		return ""
	}

	if lipgloss.Width(s) <= width {
		return s
	}

	return lipgloss.NewStyle().MaxWidth(width).Render(s)
}

func clampInt(v, low, high int) int {
	return max(low, min(v, high))
}

type keyHint struct {
	key  string
	desc string
}

// helpLine renders key hints as "key desc • key desc".
func helpLine(hints ...keyHint) string {
	parts := make([]string, 0, len(hints))

	for _, hint := range hints {
		parts = append(
			parts,
			keyStyle.Render(hint.key)+" "+descStyle.Render(hint.desc),
		)
	}

	return strings.Join(parts, separatorStyle.Render(" • "))
}

// progressBar renders a block progress bar of the given width.
func progressBar(value, total, width int) string {
	width = max(1, width)

	filled := 0

	if total > 0 {
		filled = clampInt(value*width/total, 0, width)
	}

	return barFillStyle.Render(strings.Repeat("█", filled)) +
		barTrackStyle.Render(strings.Repeat("░", width-filled))
}
