package ui

import (
	"context"
	"time"

	tea "charm.land/bubbletea/v2"

	"gh-release/internal/service"
)

func (m *Model) startFetch() tea.Cmd {
	if m.fetchCancel != nil {
		m.fetchCancel()
	}

	m.fetchGen++
	m.lastRefresh = time.Now()

	m.fetchCtx, m.fetchCancel = context.WithCancel(context.Background())

	m.fetchResults = m.service.Fetch(
		m.fetchCtx,
		m.repos,
	)

	return waitForResult(m.fetchResults, m.fetchGen)
}

func waitForResult(ch <-chan service.Result, gen int) tea.Cmd {
	return func() tea.Msg {
		result, ok := <-ch

		if !ok {
			return fetchCompleteMsg{gen: gen}
		}

		return repositoryResultMsg{
			index:  result.Index,
			result: result.Result,
			gen:    gen,
		}
	}
}
