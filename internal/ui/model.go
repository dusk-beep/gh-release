package ui

import (
	"context"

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

	downloader *downloader.Downloader
	downloadCh chan downloadEvent

	releaseMarkdown string
	releaseTitle    string
	status          string

	repos []model.Repository

	results []model.RepositoryResult

	displayOrder []int

	spinner spinner.Model

	table table.Model

	width  int
	height int

	releaseScroll int

	assetCursor   int
	selectedIndex int

	downloaded    int
	downloadTotal int

	loading bool

	showAssets  bool
	downloading bool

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
		service:    svc,
		repos:      repos,
		results:    results,
		table:      newTable(),
		spinner:    spinner.New(),
		downloader: downloader.New("/data/data/com.termux/files/home/ketal/"),
		loading:    true,
	}
}
