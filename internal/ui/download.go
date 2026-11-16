package ui

import (
	"context"

	tea "charm.land/bubbletea/v2"
)

type downloadEvent struct {
	downloaded int
	total      int
	path       string
	err        error
	done       bool
}

func waitForDownload(ch <-chan downloadEvent) tea.Cmd {
	return func() tea.Msg {
		return <-ch
	}
}

func (m *Model) downloadSelectedAssetCmd() tea.Cmd {
	release, ok := m.selectedRelease()
	if !ok || m.assetCursor < 0 || m.assetCursor >= len(release.Assets) {
		return nil
	}

	if m.downloading {
		return nil
	}

	asset := release.Assets[m.assetCursor]

	ch := make(chan downloadEvent, 1)

	m.downloadCh = ch
	m.downloading = true
	m.downloaded = 0
	m.downloadTotal = asset.Size

	return func() tea.Msg {
		go func() {
			path, err := m.downloader.Download(
				context.Background(),
				asset,
				func(downloaded, total int) {
					event := downloadEvent{
						downloaded: downloaded,
						total:      total,
					}

					// Keep only the latest progress update.
					select {
					case ch <- event:
					default:
						select {
						case <-ch:
						default:
						}
						ch <- event
					}
				},
			)

			ch <- downloadEvent{
				path: path,
				err:  err,
				done: true,
			}
		}()

		return <-ch
	}
}
