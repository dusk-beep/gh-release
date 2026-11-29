package gitlab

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

func newTestProvider(
	t *testing.T,
	mux *http.ServeMux,
) *Provider {
	t.Helper()

	server := httptest.NewServer(mux)
	t.Cleanup(server.Close)

	return &Provider{
		client:  http.DefaultClient,
		apiBase: server.URL + "/api/v4",
	}
}

func respond(status int, body string) http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.WriteHeader(status)
		fmt.Fprint(w, body)
	}
}

const projectPath = "/api/v4/projects/octo%2Fhello"

func TestLatestReleaseFallbackToTag(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusNotFound, `{"message":"404 Not found"}`),
	)

	// Newest tag deliberately not first.
	mux.HandleFunc(
		"GET "+projectPath+"/repository/tags",
		respond(http.StatusOK, `[
                        {"name":"v1.1.0","commit":{"created_at":"2026-01-01T00:00:00Z"}},
                        {"name":"v1.2.0","commit":{"created_at":"2026-02-02T08:00:00Z"}},
                        {"name":"v1.2.0-rc1","commit":{"created_at":"2026-02-01T08:00:00Z"}}
                ]`),
	)

	got, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if !got.FromTag {
		t.Errorf("FromTag = false, want true")
	}

	if got.Tag != "v1.2.0" || got.Name != "v1.2.0" {
		t.Errorf("tag = %q %q, want v1.2.0", got.Tag, got.Name)
	}

	want := time.Date(2026, 2, 2, 8, 0, 0, 0, time.UTC)

	if !got.PublishedAt.Equal(want) {
		t.Errorf("published = %v, want %v", got.PublishedAt, want)
	}
}

func TestLatestReleaseFallbackOnForbidden(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusForbidden, `{"message":"403 Forbidden"}`),
	)

	mux.HandleFunc(
		"GET "+projectPath+"/repository/tags",
		respond(http.StatusOK, `[{"name":"v9.9.9","commit":{}}]`),
	)

	got, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if !got.FromTag || got.Tag != "v9.9.9" {
		t.Errorf("got tag %q FromTag=%v, want v9.9.9 true", got.Tag, got.FromTag)
	}
}

func TestLatestReleaseFallbackMissingRepository(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusNotFound, `{"message":"404 Project Not Found"}`),
	)

	mux.HandleFunc(
		"GET "+projectPath+"/repository/tags",
		respond(http.StatusNotFound, `{"message":"404 Project Not Found"}`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err == nil || err.Error() != "repository not found" {
		t.Errorf("err = %v, want repository not found", err)
	}
}

func TestLatestReleaseFallbackNoTags(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusNotFound, `{"message":"404 Not found"}`),
	)

	mux.HandleFunc(
		"GET "+projectPath+"/repository/tags",
		respond(http.StatusOK, `[]`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err == nil || err.Error() != "no releases or tags" {
		t.Errorf("err = %v, want no releases or tags", err)
	}
}

func TestLatestReleaseOtherErrorsNotFallback(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusInternalServerError, `{}`),
	)

	_, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err == nil || !strings.Contains(err.Error(), "500") {
		t.Errorf("err = %v, want HTTP 500 error", err)
	}
}

func TestLatestReleaseNormalPath(t *testing.T) {
	mux := http.NewServeMux()

	mux.HandleFunc(
		"GET "+projectPath+"/releases/permalink/latest",
		respond(http.StatusOK, `{
                        "tag_name": "v2.0.0",
                        "name": "v2.0.0",
                        "description": "notes",
                        "released_at": "2026-03-01T12:00:00Z",
                        "created_at": "2026-02-28T12:00:00Z",
                        "_links": {"web": "https://gitlab.com/octo/hello/-/releases/v2.0.0"}
                }`),
	)

	got, err := newTestProvider(t, mux).LatestRelease(
		context.Background(),
		model.Repository{Provider: "gitlab", Owner: "octo", Name: "hello"},
	)
	if err != nil {
		t.Fatalf("LatestRelease: %v", err)
	}

	if got.FromTag {
		t.Errorf("FromTag = true, want false")
	}

	if got.Tag != "v2.0.0" || got.Body != "notes" {
		t.Errorf("release = %q %q", got.Tag, got.Body)
	}

	if got.URL != "https://gitlab.com/octo/hello/-/releases/v2.0.0" {
		t.Errorf("url = %q", got.URL)
	}
}
