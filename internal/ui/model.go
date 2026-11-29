package ui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"

	"gh-release/internal/downloader"
	"gh-release/internal/model"
	"gh-release/internal/service"
)

type Model struct {
	fetchCtx     context.Context
	service      *service.Service
	fetchCancel  context.CancelFunc
	fetchResults <-chan service.Result

	currentRelease  model.Release
	releaseMarkdown string
	repos           []model.Repository

	results []model.RepositoryResult

	displayOrder []int

	lastRefresh time.Time

	spinner spinner.Model

	table table.Model

	width  int
	height int

	releaseScroll int

	loading    bool
	downloader *downloader.Downloader
	status     string

	showAssets      bool
	assetCursor     int
	assetScroll     int
	assetListHeight int
	selectedIndex   int

	downloaded    int
	downloadTotal int
	downloading   bool
	downloadCh    chan downloadEvent

	showRelease bool
}

func New(svc *service.Service, repos []model.Repository) Model {
	results := make([]model.RepositoryResult, len(repos))

	for i, repo := range repos {
		results[i] = model.RepositoryResult{
			Repository: repo,
		}
	}

	return Model{
		service:         svc,
		repos:           repos,
		results:         results,
		table:           newTable(),
		spinner:         spinner.New(),
		downloader:      downloader.New("/data/data/com.termux/files/home/ketal/"),
		loading:         true,
		assetListHeight: 10,
	}
}

func (m Model) frameWidth() int {
	return max(60, m.width)
}

func (m Model) innerWidth() int {
	return m.frameWidth() - 4
}
