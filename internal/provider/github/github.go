package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"time"

	"github.com/google/go-github/v91/github"

	"gh-release/internal/model"
	"gh-release/internal/provider"
	"gh-release/internal/tags"
)

type Provider struct {
	client *github.Client
}

func New(token string) (*Provider, error) {
	var options []github.ClientOptionsFunc

	if token != "" {
		options = append(options, github.WithAuthToken(token))
	}

	client, err := github.NewClient(options...)
	if err != nil {
		return nil, fmt.Errorf("create github client: %w", err)
	}

	return &Provider{client: client}, nil
}

func (p *Provider) Name() string {
	return "github"
}

func (p *Provider) LatestRelease(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	r, _, err := p.client.Repositories.GetLatestRelease(
		ctx,
		repo.Owner,
		repo.Name,
	)
	if err != nil {
		// A 404 means the repository has no releases (or does not
		// exist); fall back to the latest tag so repositories without
		// releases still show up.
		if isNotFound(err) {
			return p.latestTag(ctx, repo)
		}

		return model.Release{}, fmt.Errorf("get latest GitHub release: %w", err)
	}

	assets := make([]model.Asset, 0, len(r.Assets))

	for _, a := range r.Assets {
		assets = append(assets, model.Asset{
			ID:          fmt.Sprintf("%d", a.GetID()),
			Name:        a.GetName(),
			URL:         a.GetURL(),
			DownloadURL: a.GetBrowserDownloadURL(),
			ContentType: a.GetContentType(),
			Size:        a.GetSize(),
		})
	}

	return model.Release{
		ID:          fmt.Sprintf("%d", r.ID),
		Repository:  repo,
		Tag:         r.TagName,
		Name:        stringValue(r.Name),
		Body:        stringValue(r.Body),
		URL:         r.HTMLURL,
		PublishedAt: timestampValue(r.PublishedAt),
		CreatedAt:   r.CreatedAt.Time,
		Prerelease:  r.Prerelease,
		Draft:       r.Draft,
		Assets:      assets,
	}, nil
}

// latestTag builds a release-less result from the newest repository tag.
// It is used when GitHub reports no releases for the repository.
func (p *Provider) latestTag(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	tagList, _, err := p.client.Repositories.ListTags(
		ctx,
		repo.Owner,
		repo.Name,
		&github.ListOptions{PerPage: 100},
	)
	if err != nil {
		if isNotFound(err) {
			return model.Release{}, fmt.Errorf("repository not found")
		}

		return model.Release{}, fmt.Errorf("list GitHub tags: %w", err)
	}

	if len(tagList) == 0 {
		return model.Release{}, fmt.Errorf("no releases or tags")
	}

	names := make([]string, 0, len(tagList))

	commitByTag := make(map[string]string, len(tagList))

	for _, t := range tagList {
		name := t.GetName()

		names = append(names, name)
		commitByTag[name] = t.GetCommit().GetSHA()
	}

	tag := tags.Latest(names)

	date := p.tagDate(ctx, repo, commitByTag[tag])

	return model.Release{
		Repository:  repo,
		Tag:         tag,
		Name:        tag,
		URL:         repo.URL() + "/releases/tag/" + tag,
		PublishedAt: date,
		CreatedAt:   date,
		FromTag:     true,
	}, nil
}

// tagDate looks up the commit behind a tag for the "published" column.
// It is best effort: without a date the row simply shows "-".
func (p *Provider) tagDate(
	ctx context.Context,
	repo model.Repository,
	sha string,
) time.Time {
	if sha == "" {
		return time.Time{}
	}

	commit, _, err := p.client.Repositories.GetCommit(
		ctx,
		repo.Owner,
		repo.Name,
		sha,
		nil,
	)
	if err != nil || commit == nil || commit.Commit == nil {
		return time.Time{}
	}

	if commit.Commit.Committer != nil {
		return commit.Commit.Committer.Date.Time
	}

	if commit.Commit.Author != nil {
		return commit.Commit.Author.Date.Time
	}

	return time.Time{}
}

func isNotFound(err error) bool {
	var e *github.ErrorResponse

	return errors.As(err, &e) &&
		e.Response != nil &&
		e.Response.StatusCode == http.StatusNotFound
}

func stringValue(value *string) string {
	if value == nil {
		return ""
	}

	return *value
}

func timestampValue(value *github.Timestamp) time.Time {
	if value == nil {
		return time.Time{}
	}

	return value.Time
}

var _ provider.Provider = (*Provider)(nil)
