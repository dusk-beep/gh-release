package ui

import (
	"os/exec"

	"charm.land/bubbles/v2/spinner"
	tea "charm.land/bubbletea/v2"
)

type startFetchMsg struct{}

func (m Model) Init() tea.Cmd {
	return tea.Batch(
		m.spinner.Tick,
		func() tea.Msg {
			return startFetchMsg{}
		},
	)
}

func (m Model) openSelectedReleaseCmd() tea.Cmd {
	row := m.table.Cursor()

	if row < 0 || row >= len(m.displayOrder) {
		return nil
	}

	index := m.displayOrder[row]
	result := m.results[index]

	if result.Err != nil {
		return func() tea.Msg {
			return releaseNotesMsg{
				err: result.Err,
			}
		}
	}

	release := result.Release

	return func() tea.Msg {
		rendered, err := renderReleaseNotes(
			release,
			max(20, m.width-4),
		)

		return releaseNotesMsg{
			title: release.Tag,
			body:  rendered,
			err:   err,
		}
	}
}

func (m Model) openSelectedRepositoryCmd() tea.Cmd {
	row := m.table.Cursor()

	if row < 0 || row >= len(m.displayOrder) {
		return nil
	}

	index := m.displayOrder[row]
	result := m.results[index]

	if result.Err != nil {
		return nil
	}

	url := result.Release.Repository.URL()
	if url == "" {
		return nil
	}

	return openBrowser(url)
}

func openBrowser(url string) tea.Cmd {
	return tea.ExecProcess(
		exec.Command("xdg-open", url),
		func(err error) tea.Msg {
			return nil
		},
	)
}

func (m Model) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	var cmds []tea.Cmd

	switch msg := msg.(type) {
	case tea.WindowSizeMsg:
		m.resize(msg.Width, msg.Height)
		m.resizeTable()

	case tea.KeyPressMsg:
		if m.showAssets {
			switch msg.String() {
			case "sc", "q":
				m.showAssets = false
				m.assetCursor = 0

			case "up", "k":
				m.assetCursor = max(0, m.assetCursor-1)

			case "down", "j":
				if release, ok := m.selectedRelease(); ok {
					m.assetCursor = min(
						len(release.Assets)-1,
						m.assetCursor+1,
					)
				}

			case "enter":
				return m, m.downloadSelectedAssetCmd()
			}

			return m, nil
		}
		if m.showRelease {
			switch msg.String() {
			case "esc", "q":
				m.showRelease = false
				m.releaseScroll = 0

			case "up", "k":
				m.releaseScroll = max(0, m.releaseScroll-1)

			case "down", "j":
				m.releaseScroll++

			case "pgup":
				m.releaseScroll = max(0, m.releaseScroll-(m.height/2))

			case "pgdown", "space":
				m.releaseScroll += m.height / 2

			case "home", "g":
				m.releaseScroll = 0

			case "end", "G":
				m.releaseScroll = max(0, m.releaseScroll+100000)

			}

			return m, nil
		}

		switch msg.String() {
		case "enter":
			return m, m.openSelectedReleaseCmd()

		case "q", "ctrl+c":
			if m.fetchCancel != nil {
				m.fetchCancel()
				m.fetchCancel = nil
			}
			return m, tea.Quit

		case "o":
			return m, m.openSelectedRepositoryCmd()

		case "d":
			row := m.table.Cursor()

			if row < 0 || row >= len(m.displayOrder) {
				return m, nil
			}

			index := m.displayOrder[row]
			result := m.results[index]

			if result.Err != nil || len(result.Release.Assets) == 0 {
				return m, nil
			}

			m.selectedIndex = index
			m.assetCursor = 0
			m.showAssets = true

			return m, nil

		}

	case startFetchMsg:
		m.loading = true
		return m, m.startFetch()

	case fetchDoneMsg:
		m.loading = false
		m.results = msg.results
		m.rebuildTable()

	case repositoryResultMsg:
		if msg.index >= 0 && msg.index < len(m.results) {
			m.results[msg.index] = msg.result
			m.rebuildTable()
		}

		if m.fetchResults == nil {
			return m, nil
		}

		return m, waitForResult(m.fetchResults)

	case fetchCompleteMsg:
		m.loading = false

		if m.fetchCancel != nil {
			m.fetchCancel()
			m.fetchCancel = nil
		}

		m.fetchCtx = nil
		m.fetchResults = nil

		m.rebuildTable()

		return m, nil

	case releaseNotesMsg:
		if msg.err != nil {
			return m, nil
		}

		m.showRelease = true
		m.releaseTitle = msg.title
		m.releaseMarkdown = msg.body
		m.releaseScroll = 0

	case downloadEvent:
		if msg.done {
			m.downloading = false
			m.downloadCh = nil

			if msg.err != nil {
				m.status = "Download failed: " + msg.err.Error()
			} else {
				m.status = "Downloaded: " + msg.path
				m.showAssets = false
				m.assetCursor = 0
			}

			return m, nil
		}

		m.downloaded = msg.downloaded
		m.downloadTotal = msg.total

		return m, waitForDownload(m.downloadCh)

	case spinner.TickMsg:
		var cmd tea.Cmd
		m.spinner, cmd = m.spinner.Update(msg)
		cmds = append(cmds, cmd)
	}

	var tableCmd tea.Cmd
	m.table, tableCmd = m.table.Update(msg)
	cmds = append(cmds, tableCmd)

	return m, tea.Batch(cmds...)
}

func (m *Model) resize(width, height int) {
	m.width = width
	m.height = height

	m.table.SetWidth(max(20, width-4))
	m.table.SetHeight(max(5, height-8))
}
