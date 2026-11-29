package forgejo

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"time"

	"gh-release/internal/model"
	"gh-release/internal/provider"
	"gh-release/internal/tags"
)

type Provider struct {
	client *http.Client
	token  string

	// baseURL is the scheme prefix before repo.Host. It defaults to
	// https and is overridden in tests.
	baseURL string
}

func New(token string) *Provider {
	return &Provider{
		client:  http.DefaultClient,
		token:   token,
		baseURL: "https://",
	}
}

func (p *Provider) Name() string {
	return "forgejo"
}

type releaseResponse struct {
	CreatedAt   *time.Time `json:"created_at"`
	PublishedAt *time.Time `json:"published_at"`
	TagName     string     `json:"tag_name"`
	Name        string     `json:"name"`
	Body        string     `json:"body"`
	HTMLURL     string     `json:"html_url"`
	ID          int64      `json:"id"`
	Prerelease  bool       `json:"prerelease"`
	Draft       bool       `json:"draft"`
}

type tagResponse struct {
	Name   string `json:"name"`
	Commit struct {
		SHA string `json:"sha"`
		URL string `json:"url"`
		// Gitea exposes the tag commit time as created_at, newer
		// Forgejo versions as created.
		CreatedAt string `json:"created_at"`
		Created   string `json:"created"`
	} `json:"commit"`
}

func (p *Provider) LatestRelease(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	release, err := p.latestRelease(ctx, repo)
	if err == nil {
		return release, nil
	}

	// The releases endpoint answers 404 when the repository has no
	// releases (or does not exist); fall back to the latest tag so
	// repositories without releases still show up.
	if forgejoStatus(err) == http.StatusNotFound {
		return p.latestTag(ctx, repo)
	}

	return model.Release{}, err
}

func (p *Provider) latestRelease(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	endpoint := fmt.Sprintf(
		"%s%s/api/v1/repos/%s/%s/releases/latest",
		p.baseURL,
		repo.Host,
		repo.Owner,
		repo.Name,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return model.Release{}, fmt.Errorf("create Forgejo request: %w", err)
	}

	if p.token != "" {
		req.Header.Set("Authorization", "token "+p.token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return model.Release{}, fmt.Errorf("request Forgejo release: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return model.Release{}, &statusError{code: resp.StatusCode}
	}

	var release releaseResponse
	if err := json.NewDecoder(resp.Body).Decode(&release); err != nil {
		return model.Release{}, fmt.Errorf("decode Forgejo release: %w", err)
	}

	result := model.Release{
		ID:         fmt.Sprintf("%d", release.ID),
		Repository: repo,
		Tag:        release.TagName,
		Body:       release.Body,
		Name:       release.Name,
		URL:        release.HTMLURL,
		Prerelease: release.Prerelease,
		Draft:      release.Draft,
	}

	if release.CreatedAt != nil {
		result.CreatedAt = release.CreatedAt.UTC()
	}

	if release.PublishedAt != nil {
		result.PublishedAt = release.PublishedAt.UTC()
	}

	return result, nil
}

// statusError carries the Forgejo response status so callers can decide
// whether to fall back to tags.
type statusError struct {
	code int
}

func (e *statusError) Error() string {
	return fmt.Sprintf("Forgejo returned HTTP %d", e.code)
}

// forgejoStatus extracts the HTTP status from a "Forgejo returned HTTP %d"
// error so the fallback can react to 404 without failing on other codes.
func forgejoStatus(err error) int {

	if e, ok := errors.AsType[*statusError](err); ok {
		return e.code
	}

	return 0
}

// latestTag builds a release-less result from the newest repository tag.
// It is used when the Forgejo host reports no releases for the repository.
func (p *Provider) latestTag(
	ctx context.Context,
	repo model.Repository,
) (model.Release, error) {
	endpoint := fmt.Sprintf(
		"%s%s/api/v1/repos/%s/%s/tags?limit=50&page=1",
		p.baseURL,
		repo.Host,
		repo.Owner,
		repo.Name,
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return model.Release{}, fmt.Errorf("create Forgejo request: %w", err)
	}

	if p.token != "" {
		req.Header.Set("Authorization", "token "+p.token)
	}

	resp, err := p.client.Do(req)
	if err != nil {
		return model.Release{}, fmt.Errorf("request Forgejo tags: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		if resp.StatusCode == http.StatusNotFound {
			return model.Release{}, fmt.Errorf("repository not found")
		}

		return model.Release{}, &statusError{code: resp.StatusCode}
	}

	var tagList []tagResponse
	if err := json.NewDecoder(resp.Body).Decode(&tagList); err != nil {
		return model.Release{}, fmt.Errorf("decode Forgejo tags: %w", err)
	}

	if len(tagList) == 0 {
		return model.Release{}, fmt.Errorf("no releases or tags")
	}

	// Tag endpoints are not ordered by version, so the newest one is
	// picked by comparing the tag names.
	names := make([]string, 0, len(tagList))

	dateByTag := make(map[string]time.Time, len(tagList))

	for _, t := range tagList {
		names = append(names, t.Name)
		dateByTag[t.Name] = bestEffortTime(t.Commit.Created, t.Commit.CreatedAt)
	}

	tag := tags.Latest(names)

	return model.Release{
		Repository:  repo,
		Tag:         tag,
		Name:        tag,
		URL:         repo.URL() + "/src/tag/" + tag,
		PublishedAt: dateByTag[tag],
		CreatedAt:   dateByTag[tag],
		FromTag:     true,
	}, nil
}

// bestEffortTime parses the first valid timestamp, returning the zero time
// instead of an error when no value is usable.
func bestEffortTime(values ...string) time.Time {
	for _, value := range values {
		if value == "" {
			continue
		}

		t, err := time.Parse(time.RFC3339, value)
		if err == nil {
			return t
		}
	}

	return time.Time{}
}

var _ provider.Provider = (*Provider)(nil)
