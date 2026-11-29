package ui

import (
	"os"
	"os/exec"
	"runtime"
	"time"

	tea "charm.land/bubbletea/v2"

	"charm.land/bubbles/v2/spinner"

	"gh-release/internal/cache"
	"gh-release/internal/model"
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
			m.innerWidth(),
			result.Stale,
		)

		return releaseNotesMsg{
			release: release,
			body:    rendered,
			err:     err,
			stale:   result.Stale,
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
	// Termux has no xdg-open; use its own URL opener when available.
	command := "xdg-open"
	if runtime.GOOS == "android" || os.Getenv("TERMUX_VERSION") != "" {
		command = "termux-open-url"
	}

	return tea.ExecProcess(
		exec.Command(command, url),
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
		m.refreshReleaseRender()

	case tea.KeyPressMsg:
		if m.showAssets {
			return m.updateAssets(msg)
		}

		if m.showRelease {
			return m.updateRelease(msg)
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

		case "r":
			return m, m.refreshCmd()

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
			m.assetScroll = 0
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
		if msg.gen != m.fetchGen {
			// A result from a cancelled/older fetch run — drop it.
			return m, nil
		}

		if msg.index >= 0 && msg.index < len(m.results) {
			m.applyFetchResult(msg.index, msg.result)
		}

		if m.fetchResults == nil {
			return m, nil
		}

		return m, waitForResult(m.fetchResults, msg.gen)

	case fetchCompleteMsg:
		if msg.gen != m.fetchGen {
			return m, nil
		}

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
		m.currentRelease = msg.release
		m.currentStale = msg.stale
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

// applyFetchResult merges a freshly fetched result into the model and the
// cache. Fetch failures never hide failures: without cached data the row
// becomes an error, with cached data the row keeps the old release and is
// flagged stale.
func (m *Model) applyFetchResult(index int, result model.RepositoryResult) {
	key := result.Repository.Key()

	previous, hadPrevious := m.cache.Get(key)

	if result.Err != nil {
		if hadPrevious && previous.Release.Tag != "" {
			// Keep the last known release visible, flagged as stale.
			result.Release = previous.Release
			result.Cached = true
			result.Stale = true
			result.Fresh = false
			result.FetchErr = result.Err

			m.cache.Set(key, cache.Entry{
				Release:   previous.Release,
				FetchedAt: previous.FetchedAt,
				Err:       result.Err.Error(),
			})
		} else {
			m.cache.Set(key, cache.Entry{
				FetchedAt: time.Now(),
				Err:       result.Err.Error(),
			})
		}
	} else {
		result.Fresh = hadPrevious &&
			!previous.Release.PublishedAt.IsZero() &&
			previous.Release.PublishedAt.Before(result.Release.PublishedAt)
		result.Cached = false
		result.Stale = false

		m.cache.Set(key, cache.Entry{
			Release:   result.Release,
			FetchedAt: time.Now(),
		})
	}

	m.results[index] = result
	m.rebuildTable()
}

func (m Model) updateAssets(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
	switch msg.String() {
	case "esc", "q":
		m.showAssets = false
		m.assetCursor = 0
		m.assetScroll = 0

	case "up", "k":
		m.assetCursor = max(0, m.assetCursor-1)
		m.clampAssetScroll()

	case "down", "j":
		if release, ok := m.selectedRelease(); ok {
			m.assetCursor = min(
				len(release.Assets)-1,
				m.assetCursor+1,
			)
			m.clampAssetScroll()
		}

	case "enter":
		return m, m.downloadSelectedAssetCmd()
	}

	return m, nil
}

func (m Model) updateRelease(msg tea.KeyPressMsg) (tea.Model, tea.Cmd) {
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

// clampAssetScroll keeps the asset list window on the cursor.
func (m *Model) clampAssetScroll() {
	list := max(1, m.assetListHeight)
	m.assetScroll = clampInt(
		m.assetScroll,
		max(0, m.assetCursor-list+1),
		m.assetCursor,
	)
}

// refreshReleaseRender re-renders the open release notes when the terminal
// is resized, so the text reflows to the new width.
func (m *Model) refreshReleaseRender() {
	m.assetListHeight = max(1, m.height-7)

	if !m.showRelease {
		return
	}

	rendered, err := renderReleaseNotes(
		m.currentRelease,
		m.innerWidth(),
		m.currentStale,
	)
	if err != nil {
		return
	}

	m.releaseMarkdown = rendered
}

// refreshCmd starts a new fetch without blanking the table: rows keep
// showing their previous (cached or live) data until fresh results arrive.
func (m Model) refreshCmd() tea.Cmd {
	if m.fetchCancel != nil {
		m.fetchCancel()
		m.fetchCancel = nil
	}

	m.status = ""
	m.showAssets = false
	m.showRelease = false
	m.loading = true

	return m.startFetch()
}

func (m *Model) resize(width, height int) {
	m.width = width
	m.height = height

	m.table.SetHeight(max(5, height-6))
	m.assetListHeight = max(1, height-7)
}
