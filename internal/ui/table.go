package ui

import (
	"sort"
	"time"

	"charm.land/bubbles/v2/table"
	"charm.land/lipgloss/v2"

	"gh-release/internal/model"
)

func newTable() table.Model {
	columns := []table.Column{
		{
			Title: "Repository",
			Width: 36,
		},
		{
			Title: "Latest release",
			Width: 30,
		},
		{
			Title: "Published",
			Width: 20,
		},
		{
			Title: "Status",
			Width: 14,
		},
	}

	t := table.New(
		table.WithColumns(columns),
		table.WithRows(nil),
		table.WithFocused(true),
		table.WithHeight(10),
	)

	styles := table.DefaultStyles()

	styles.Header = styles.Header.
		Bold(true).
		Foreground(lipgloss.Color("252")).
		BorderBottom(true).
		BorderForeground(lipgloss.Color("240"))

	styles.Selected = lipgloss.NewStyle().
		Bold(true).
		Foreground(lipgloss.Color("15")).
		Background(lipgloss.Color("236"))

	t.SetStyles(styles)

	return t
}

func (m *Model) rebuildTable() {
	indices := make([]int, len(m.results))

	for i := range indices {
		indices[i] = i
	}

	sort.SliceStable(indices, func(i, j int) bool {
		a := m.results[indices[i]].Release.PublishedAt
		b := m.results[indices[j]].Release.PublishedAt

		if a.IsZero() {
			return false
		}

		if b.IsZero() {
			return true
		}

		return a.After(b)
	})

	m.displayOrder = indices

	rows := make([]table.Row, 0, len(indices))

	for _, index := range indices {
		rows = append(rows, resultRow(m.results[index]))
	}

	m.table.SetRows(rows)
}

func resultRow(result model.RepositoryResult) table.Row {
	if result.Err != nil {
		return table.Row{
			formatRepository(result.Repository),
			"",
			"",
			errorStyle.Render(shortError(result.Err)),
		}
	}

	release := result.Release

	if release.Tag == "" {
		return table.Row{
			formatRepository(result.Repository),
			pendingStyle.Render("fetching…"),
			"",
			"",
		}
	}

	return table.Row{
		formatRepository(release.Repository),
		releaseName(release, result.Fresh),
		formatPublished(release.PublishedAt),
		releaseRowStatus(result),
	}
}

func formatRepository(repo model.Repository) string {
	return repositoryOwnerStyle.Render(repo.Owner) +
		repositorySeparatorStyle.Render("/") +
		repositoryNameStyle.Render(repo.Name)
}

func releaseName(release model.Release, fresh bool) string {
	if fresh {
		return freshStyle.Render(release.Tag)
	}

	return releaseStyle.Render(release.Tag)
}

// releaseRowStatus renders the status column, including the cache state
// of the row (cached, stale) next to the release kind.
func releaseRowStatus(result model.RepositoryResult) string {
	kind := releaseStatus(result.Release)

	switch {
	case result.Stale:
		return kind + " " + statusStaleStyle.Render("stale")

	case result.Cached:
		return kind + " " + statusCachedStyle.Render("cached")

	case result.Fresh:
		return kind + " " + freshStyle.Render("new")

	default:
		return kind
	}
}

func formatPublished(t time.Time) string {
	if t.IsZero() {
		return descStyle.Render("-")
	}

	age := time.Since(t)

	if age >= 30*24*time.Hour {
		return oldStyle.Render(t.Format("2006-01-02"))
	}

	text := formatRelative(t)

	if age < 24*time.Hour {
		return freshStyle.Render(text)
	}

	return oldStyle.Render(text)
}

func releaseStatus(release model.Release) string {
	switch {
	case release.FromTag:
		return statusTagStyle.Render("tag")

	case release.Draft:
		return statusDraftStyle.Render("draft")

	case release.Prerelease:
		return statusPrereleaseStyle.Render("pre-release")

	default:
		return statusReleaseStyle.Render("release")
	}
}

func shortError(err error) string {
	const maxLength = 24

	s := err.Error()

	if len(s) <= maxLength {
		return s
	}

	return s[:maxLength-3] + "..."
}

// resizeTable recomputes column widths. Bubbles renders every cell with
// (0, 1) padding, so each column costs width + 2 — the widths below are
// distributed over the space that is left after that padding, which keeps
// the total row width inside the frame and stops the last column from
// being cut off.
func (m *Model) resizeTable() {
	inner := m.innerWidth()

	usable := max(8, inner-8)

	repositoryWidth := max(12, usable*36/100)
	releaseWidth := max(10, usable*32/100)
	publishedWidth := max(10, usable*16/100)
	statusWidth := usable - repositoryWidth - releaseWidth - publishedWidth

	m.table.SetColumns([]table.Column{
		{
			Title: "Repository",
			Width: repositoryWidth,
		},
		{
			Title: "Latest release",
			Width: releaseWidth,
		},
		{
			Title: "Published",
			Width: publishedWidth,
		},
		{
			Title: "Status",
			Width: statusWidth,
		},
	})

	m.table.SetWidth(inner)
}
