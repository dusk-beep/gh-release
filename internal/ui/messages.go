package ui

import "gh-release/internal/model"

type fetchDoneMsg struct {
	results []model.RepositoryResult
}

type releaseNotesMsg struct {
	err     error
	release model.Release
	body    string
	stale   bool
}

type repositoryResultMsg struct {
	result model.RepositoryResult
	index  int
	gen    int // fetch generation this result belongs to
}

type fetchCompleteMsg struct {
	gen int
}
