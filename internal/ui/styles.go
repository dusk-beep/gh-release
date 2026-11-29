package ui

import "charm.land/lipgloss/v2"

var (
	titleStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("15"))

	metaStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	boxBorderStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("238"))

	repositoryOwnerStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("7"))

	repositorySeparatorStyle = lipgloss.NewStyle().
					Foreground(lipgloss.Color("8"))

	repositoryNameStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("14")).
				Bold(true)

	releaseStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("15")).
			Bold(true)

	freshStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	oldStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("214"))

	pendingStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	statusReleaseStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("14"))

	statusPrereleaseStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("11"))

	statusDraftStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("8"))

	statusTagStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("13"))

	statusCachedStyle = lipgloss.NewStyle().
				Foreground(lipgloss.Color("241"))

	statusStaleStyle = lipgloss.NewStyle().
				Bold(true).
				Foreground(lipgloss.Color("214"))

	errorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("9"))

	footerStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	separatorStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("8"))

	fetchingStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("11"))

	keyStyle = lipgloss.NewStyle().
			Bold(true).
			Foreground(lipgloss.Color("14"))

	descStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("241"))

	barFillStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("10"))

	barTrackStyle = lipgloss.NewStyle().
			Foreground(lipgloss.Color("238"))

	selectedItemStyle = lipgloss.NewStyle().
				Bold(true).
				Background(lipgloss.Color("236"))
)
