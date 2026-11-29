package gitlab

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"time"

	"gh-release/internal/model"
	"gh-release/internal/provider"
	"gh-release/internal/tags"
)

type Provider struct {
	client *http.Client
	token  string

	// apiBase points at the GitLab API root. It defaults to gitlab.com
	// and is overridden in tests.
	apiBase string
}

func New(token string) *Provider {
	return &Provider{
		client:  http.DefaultClient,
		token:   token,
		apiBase: "https://gitlab.com/api/v4",
	}
}

func (p *Provider) Name() string {
	return "gitlab"
}

type releaseResponse struct {
	TagName     string `json:"tag_name"`
	Name        string `json:"name"`
	CreatedAt   string `json:"created_at"`
	Description string `json:"description"`
	ReleasedAt  string `json:"released_at"`
	Links       struct {
		Web string `json:"web"`
	} `json:"_links"`
}

type tagResponse struct {
	Name   string `json:"name"`
	Commit struct {
		CreatedAt string `json:"created_at"`
	} `json:"commit"`
}

// httpError carries the GitLab response status so callers can decide
// whether to fall back to tags.
type httpError struct {
	code int
}

func (e *httpError) Error() string {
	return fmt.Sprintf("GitLab returned HTTP %d", e.code)
}

func (p *Provider) LatestRelease(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	project := url.PathEscape(repo.Owner + "/" + repo.Name)

	release, err := p.latestRelease(ctx, project, repo)
	if err == nil {
		return release, nil
	}

	// GitLab answers 404 when the project has no releases and 403 when
	// releases are disabled for it; fall back to the latest tag so
	// repositories without releases still show up.
	var e *httpError

	if errors.As(err, &e) &&
		(e.code == http.StatusNotFound || e.code == http.StatusForbidden) {
		return p.latestTag(ctx, project, repo)
	}

	return model.Release{}, err
}

func (p *Provider) latestRelease(
	ctx context.Context,
	project string,
	repo model.Repository,
) (model.Release, error) {
	endpoint := fmt.Sprintf(
		"%s/projects/%s/releases/permalink/latest",
		p.apiBase,
		project,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return model.Release{}, fmt.Errorf("create GitLab request: %w", err)
	}

	if p.token != "" {
		req.Header.Set("PRIVATE-TOKEN", p.token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return model.Release{}, fmt.Errorf("request GitLab release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.Release{}, &httpError{code: resp.StatusCode}
	}

	var release releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return model.Release{}, fmt.Errorf("decode GitLab release: %w", err)
	}

	publishedAt, err := parseTime(release.ReleasedAt)
	if err != nil {
		return model.Release{}, fmt.Errorf("parse GitLab release time: %w", err)
	}

	createdAt, err := parseTime(release.CreatedAt)
	if err != nil {
		return model.Release{}, fmt.Errorf("parse GitLab creation time: %w", err)
	}

	return model.Release{
		ID:          release.TagName,
		Repository:  repo,
		Body:        release.Description,
		Tag:         release.TagName,
		Name:        release.Name,
		URL:         release.Links.Web,
		PublishedAt: publishedAt,
		CreatedAt:   createdAt,
	}, nil
}

// latestTag builds a release-less result from the newest repository tag.
// It is used when GitLab reports no releases for the project.
func (p *Provider) latestTag(
	ctx context.Context,
	project string,
	repo model.Repository,
) (model.Release, error) {
	endpoint := fmt.Sprintf(
		"%s/projects/%s/repository/tags"+
			"?order_by=updated&sort=desc&per_page=100",
		p.apiBase,
		project,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return model.Release{}, fmt.Errorf("create GitLab request: %w", err)
	}

	if p.token != "" {
		req.Header.Set("PRIVATE-TOKEN", p.token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return model.Release{}, fmt.Errorf("request GitLab tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return model.Release{}, fmt.Errorf("repository not found")
		}

		return model.Release{}, &httpError{code: resp.StatusCode}
	}

	var tagList []tagResponse
	if err := json.NewDecoder(resp.Body).Decode(&tagList); err != nil {
		return model.Release{}, fmt.Errorf("decode GitLab tags: %w", err)
	}

	if len(tagList) == 0 {
		return model.Release{}, fmt.Errorf("no releases or tags")
	}

	names := make([]string, 0, len(tagList))

	dateByTag := make(map[string]time.Time, len(tagList))

	for _, t := range tagList {
		names = append(names, t.Name)
		dateByTag[t.Name] = bestEffortTime(t.Commit.CreatedAt)
	}

	tag := tags.Latest(names)

	return model.Release{
		Repository:  repo,
		Tag:         tag,
		Name:        tag,
		URL:         repo.URL() + "/-/tags",
		PublishedAt: dateByTag[tag],
		CreatedAt:   dateByTag[tag],
		FromTag:     true,
	}, nil
}

func parseTime(value string) (time.Time, error) {
	if value == "" {
		return time.Time{}, nil
	}

	return time.Parse(time.RFC3339, value)
}

// bestEffortTime parses a timestamp, returning the zero time instead of an
// error when the value is missing or malformed.
func bestEffortTime(value string) time.Time {
	t, err := parseTime(value)
	if err != nil {
		return time.Time{}
	}

	return t
}

var _ provider.Provider = (*Provider)(nil)
