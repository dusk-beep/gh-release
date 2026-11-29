package ui

import "gh-release/internal/model"

type fetchDoneMsg struct {
	results []model.RepositoryResult
}

type releaseNotesMsg struct {
	err     error
	release model.Release
	body    string
}

type repositoryResultMsg struct {
	result model.RepositoryResult
	index  int
}

type fetchCompleteMsg struct{}
