package github

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/google/go-github/v91/github"

	"gh-release/internal/model"
)

// newTestProvider builds a provider pointed at a test server. go-github
// prefixes enterprise URLs with /api/v3/, so test handlers must use that
// prefix too.
func newTestProvider(t *testing.T, mux *http.ServeMux) *Provider {
	t.Helper()

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	client, err := github.NewClient(
		github.WithEnterpriseURLs(server.URL, server.URL),
		github.WithDisableRateLimitCheck(),
	)
	if err != nil {
		t.Fatalf("create github client: %v", err)
	}

	return &Provider{client: client}
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}
}

func TestLatestReleaseFallbackToTag(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v3/repos/octo/hello/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	// Deliberately unordered, with the newest version in the middle.
	mux.HandleFunc(
		"GET /api/v3/repos/octo/hello/tags",
		respond(http.StatusOK, `[
			{"name":"v2.9.0","commit":{"sha":"sha-290","url":"c1"}},
			{"name":"v2.10.0","commit":{"sha":"sha-2010","url":"c2"}},
			{"name":"v2.9.0-rc1","commit":{"sha":"sha-rc1","url":"c3"}}
		]`),
	)

	mux.HandleFunc(
		"GET /api/v3/repos/octo/hello/commits/sha-2010",
		respond(http.StatusOK, `{
			"sha":"sha-2010",
			"commit":{"committer":{"name":"c","date":"2026-01-15T10:30:00Z"}}
		}`),
	)

	got, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "github", Owner: "octo", Name: "hello"},
	)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if !got.FromTag {
		t.Errorf("FromTag = false, want true")
	}

	if got.Tag != "v2.10.0" || got.Name != "v2.10.0" {
		t.Errorf("tag = %q %q, want v2.10.0", got.Tag, got.Name)
	}

	want := time.Date(2026, 1, 15, 10, 30, 0, 0, time.UTC)

	if !got.PublishedAt.Equal(want) {
		t.Errorf("published = %v, want %v", got.PublishedAt, want)
	}

	if len(got.Assets) != 0 {
		t.Errorf("assets = %d, want 0", len(got.Assets))
	}
}

func TestLatestReleaseFallbackMissingRepository(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v3/repos/octo/gone/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	mux.HandleFunc(
		"GET /api/v3/repos/octo/gone/tags",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "github", Owner: "octo", Name: "gone"},
	)
	if err == nil || err.Error() != "repository not found" {
		t.Errorf("err = %v, want repository not found", err)
	}
}

func TestLatestReleaseFallbackNoTags(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v3/repos/octo/empty/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	mux.HandleFunc(
		"GET /api/v3/repos/octo/empty/tags",
		respond(http.StatusOK, `[]`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "github", Owner: "octo", Name: "empty"},
	)
	if err == nil || err.Error() != "no releases or tags" {
		t.Errorf("err = %v, want no releases or tags", err)
	}
}

func TestLatestReleaseOtherErrorsNotFallback(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v3/repos/octo/broken/releases/latest",
		respond(http.StatusInternalServerError, `{}`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "github", Owner: "octo", Name: "broken"},
	)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v, want HTTP 500 error", err)
	}

	if errors.Is(err, context.Canceled) {
		t.Errorf("err = %v, unexpected cancellation", err)
	}
}

func TestLatestReleaseNormalPath(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET /api/v3/repos/octo/hello/releases/latest",
		respond(http.StatusOK, `{
			"id": 7,
			"tag_name": "v3.0.0",
			"name": "v3.0.0 release",
			"body": "notes",
			"html_url": "https://github.com/octo/hello/releases/v3.0.0",
			"published_at": "2026-02-01T00:00:00Z",
			"created_at": "2026-01-31T00:00:00Z",
			"prerelease": true,
			"draft": false,
			"assets": [
				{
					"id": 9,
					"name": "bin.zip",
					"size": 128,
					"content_type": "application/zip",
					"browser_download_url": "https://dl"
				}
			]
		}`),
	)

	got, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "github", Owner: "octo", Name: "hello"},
	)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if got.FromTag {
		t.Errorf("FromTag = true, want false")
	}

	if got.Tag != "v3.0.0" || got.Name != "v3.0.0 release" || got.Body != "notes" {
		t.Errorf("release = %q %q %q", got.Tag, got.Name, got.Body)
	}

	if !got.Prerelease {
		t.Errorf("prerelease = false, want true")
	}

	if len(got.Assets) != 1 || got.Assets[0].Name != "bin.zip" {
		t.Errorf("assets = %v", got.Assets)
	}
}
