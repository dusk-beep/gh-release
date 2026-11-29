package forgejo

import (
	"context"
	"fmt"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"gh-release/internal/model"
)

func newTestProvider(t *testing.T, mux *http.ServeMux) (*Provider, model.Repository) {
	t.Helper()

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	host := strings.TrimPrefix(server.URL, "http://")

	return &Provider{
			client:  http.DefaultClient,
			baseURL: "http://",
		},
		model.Repository{
			Provider: "forgejo",
			Host:     host,
			Owner:    "octo",
			Name:     "hello",
		}
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}
}

const repoPath = "/api/v1/repos/octo/hello"

func TestLatestReleaseFallbackToTag(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	// Real-world codeberg ordering: not sorted by version, newest tag
	// is not first. Newer Forgejo hosts expose the tag time as "created".
	mux.HandleFunc(
		"GET "+repoPath+"/tags",
		respond(http.StatusOK, `[
                        {"name":"v17.0.2","commit":{"sha":"a","created":"2026-01-10T06:00:00Z"}},
                        {"name":"v15.0.12","commit":{"sha":"b","created":"2025-06-01T06:00:00Z"}},
                        {"name":"v17.0.1","commit":{"sha":"c","created":"2026-01-02T06:00:00Z"}}
                ]`),
	)

	provider, repo := newTestProvider(t, mux)

	got, err := provider.LatestRelease(context.Background(), repo)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if !got.FromTag {
		t.Errorf("FromTag = false, want true")
	}

	if got.Tag != "v17.0.2" || got.Name != "v17.0.2" {
		t.Errorf("tag = %q %q, want v17.0.2", got.Tag, got.Name)
	}

	want := time.Date(2026, 1, 10, 6, 0, 0, 0, time.UTC)

	if !got.PublishedAt.Equal(want) {
		t.Errorf("published = %v, want %v", got.PublishedAt, want)
	}
}

func TestLatestReleaseFallbackCreatedAtField(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	// Older Gitea/Forgejo hosts expose the tag time as "created_at".
	mux.HandleFunc(
		"GET "+repoPath+"/tags",
		respond(http.StatusOK, `[
                        {"name":"v1.5.0","commit":{"sha":"a","created_at":"2025-05-05T05:05:05Z"}},
                        {"name":"v1.4.0","commit":{"sha":"b","created_at":"2025-04-04T04:04:04Z"}}
                ]`),
	)

	provider, repo := newTestProvider(t, mux)

	got, err := provider.LatestRelease(context.Background(), repo)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if got.Tag != "v1.5.0" {
		t.Errorf("tag = %q, want v1.5.0", got.Tag)
	}

	want := time.Date(2025, 5, 5, 5, 5, 5, 0, time.UTC)

	if !got.PublishedAt.Equal(want) {
		t.Errorf("published = %v, want %v", got.PublishedAt, want)
	}
}

func TestLatestReleaseFallbackMissingRepository(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	mux.HandleFunc(
		"GET "+repoPath+"/tags",
		respond(http.StatusNotFound, `{"message":"The target couldn't be found."}`),
	)

	provider, repo := newTestProvider(t, mux)

	_, err := provider.LatestRelease(context.Background(), repo)
	if err == nil || err.Error() != "repository not found" {
		t.Errorf("err = %v, want repository not found", err)
	}
}

func TestLatestReleaseFallbackNoTags(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusNotFound, `{"message":"Not Found"}`),
	)

	mux.HandleFunc(
		"GET "+repoPath+"/tags",
		respond(http.StatusOK, `[]`),
	)

	provider, repo := newTestProvider(t, mux)

	_, err := provider.LatestRelease(context.Background(), repo)
	if err == nil || err.Error() != "no releases or tags" {
		t.Errorf("err = %v, want no releases or tags", err)
	}
}

func TestLatestReleaseOtherErrorsNotFallback(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusInternalServerError, `{}`),
	)

	provider, repo := newTestProvider(t, mux)

	_, err := provider.LatestRelease(context.Background(), repo)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v, want HTTP 500 error", err)
	}
}

func TestLatestReleaseNormalPath(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+repoPath+"/releases/latest",
		respond(http.StatusOK, `{
                        "id": 3,
                        "tag_name": "v2.0.0",
                        "name": "v2.0.0",
                        "body": "notes",
                        "html_url": "https://host/octo/hello/releases/tag/v2.0.0",
                        "published_at": "2026-02-01T12:00:00Z",
                        "created_at": "2026-02-01T11:00:00Z",
                        "prerelease": true,
                        "draft": false
                }`),
	)

	provider, repo := newTestProvider(t, mux)

	got, err := provider.LatestRelease(context.Background(), repo)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if got.FromTag {
		t.Errorf("FromTag = true, want false")
	}

	if got.Tag != "v2.0.0" || got.Body != "notes" || !got.Prerelease {
		t.Errorf("release = %q %q prerelease=%v", got.Tag, got.Body, got.Prerelease)
	}
}
