package ui

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	tea "charm.land/bubbletea/v2"
	"charm.land/lipgloss/v2"
	"github.com/charmbracelet/x/ansi"

	"gh-release/internal/cache"
	"gh-release/internal/model"
)

func sampleResults() []model.RepositoryResult {
	repo := func(owner, name string) model.Repository {
		return model.Repository{Provider: "github", Owner: owner, Name: name}
	}

	return []model.RepositoryResult{
		{
			Repository: repo("charmbracelet", "bubbletea"),
			Release: model.Release{
				Repository:  repo("charmbracelet", "bubbletea"),
				Tag:         "v2.1.2",
				Name:        "Bubble Tea v2",
				PublishedAt: time.Now().Add(-2 * time.Hour),
				Body: "A very long release body with [links](https://github.com/charmbracelet/bubbletea/releases/tag/v2.1.2) that could overflow the frame if not clipped properly.\n\n" +
					strings.Repeat("Paragraph of notes with `inline code` and **bold** text.\n\n", 30) +
					"```go\nfunc main() {\n\tfmt.Println(\"hello world\")\n}\n```\n\n- item one\n- item two\n- item three\n\n| Col A | Col B |\n| ----- | ----- |\n| one   | two   |",
				Assets: []model.Asset{
					{Name: "bubbletea_darwin_arm64.tar.gz", Size: 5 * 1024 * 1024},
					{Name: "bubbletea_linux_amd64.tar.gz", Size: 6 * 1024 * 1024},
				},
			},
		},
		{
			Repository: repo("golang", "go"),
			Release: model.Release{
				Repository:  repo("golang", "go"),
				Tag:         "go1.26.7",
				FromTag:     true,
				PublishedAt: time.Now().Add(-3 * 24 * time.Hour),
			},
		},
		{
			// Fetch failed, but a cached release exists — stale row.
			Repository: repo("gitlab-org", "gitlab"),
			Release: model.Release{
				Repository:  repo("gitlab-org", "gitlab"),
				Tag:         "v17.4.0",
				PublishedAt: time.Now().Add(-48 * time.Hour),
			},
			Cached:   true,
			Stale:    true,
			FetchErr: errors.New("Get \"https://gitlab.com\": dial tcp: no route"),
		},
		{
			Repository: repo("pending", "repo"),
		},
	}
}

type assertError string

func (e assertError) Error() string { return string(e) }

func checkFrameAlignment(t *testing.T, name string, view tea.View, width int) {
	t.Helper()

	lines := strings.Split(view.Content, "\n")

	for i, line := range lines {
		if got := lipgloss.Width(line); got != width {
			t.Errorf(
				"%s: line %d has width %d, want %d: %q",
				name, i+1, got, width, line,
			)
		}
	}

	if len(lines) < 5 {
		t.Errorf("%s: view has only %d lines", name, len(lines))
	}
}

func newTestModel(t *testing.T, repos []model.Repository) Model {
	t.Helper()

	return New(nil, repos, nil, t.TempDir())
}

func TestViewFrameAlignment(t *testing.T) {
	sizes := [][2]int{
		{60, 8},
		{60, 16},
		{80, 24},
		{100, 30},
		{120, 40},
		{200, 50},
	}

	for _, size := range sizes {
		width, height := size[0], size[1]

		m := newTestModel(t, []model.Repository{})
		m.results = sampleResults()
		m.resize(width, height)
		m.resizeTable()
		m.rebuildTable()
		m.loading = false

		t.Run(fmt.Sprintf("main-%dx%d", width, height), func(t *testing.T) {
			checkFrameAlignment(t, "main", m.View(), width)
		})

		t.Run(fmt.Sprintf("release-%dx%d", width, height), func(t *testing.T) {
			rendered, err := renderReleaseNotes(
				m.results[0].Release,
				m.innerWidth(),
				false,
			)
			if err != nil {
				t.Fatalf("renderReleaseNotes: %v", err)
			}

			m.showRelease = true
			m.currentRelease = m.results[0].Release
			m.releaseMarkdown = rendered

			checkFrameAlignment(t, "release", m.View(), width)
		})

		t.Run(fmt.Sprintf("assets-%dx%d", width, height), func(t *testing.T) {
			m.showRelease = false
			m.showAssets = true
			m.selectedIndex = 0
			m.assetCursor = 1

			checkFrameAlignment(t, "assets", m.View(), width)
		})
	}
}

func TestReleaseNotesClipping(t *testing.T) {
	inner := 56

	long := model.Release{
		Tag:  "v1.0.0",
		Body: strings.Repeat("AnUnbreakableWordWithoutSpacesThatIsWayTooLongForTheFrame ", 20),
	}

	rendered, err := renderReleaseNotes(long, inner, false)
	if err != nil {
		t.Fatalf("renderReleaseNotes: %v", err)
	}

	for i, line := range strings.Split(rendered, "\n") {
		if got := lipgloss.Width(line); got > inner {
			t.Errorf("line %d width %d exceeds inner width %d", i+1, got, inner)
		}
	}
}

func TestTagFallbackStatusShown(t *testing.T) {
	release := model.Release{Tag: "v1.0.0", FromTag: true}

	if got := releaseStatus(release); got == statusReleaseStyle.Render("release") {
		t.Errorf("FromTag release rendered as regular release: %q", got)
	}
}

func TestApplyFetchResultStaleKeepsCache(t *testing.T) {
	dir := t.TempDir()

	repo := model.Repository{Provider: "github", Owner: "o", Name: "r"}
	c := cache.New(filepath.Join(dir, "cache.json"))
	old := time.Now().Add(-2 * time.Hour)

	if err := c.Set(repo.Key(), cache.Entry{
		Release: model.Release{
			Repository:  repo,
			Tag:         "v1.0.0",
			PublishedAt: old,
		},
		FetchedAt: old,
	}); err != nil {
		t.Fatalf("seed cache: %v", err)
	}

	m := New(nil, []model.Repository{repo}, c, dir)

	// The row should be seeded from the cache.
	if !m.results[0].Cached || m.results[0].Release.Tag != "v1.0.0" {
		t.Fatalf("cache seed failed: %+v", m.results[0])
	}

	// Fetch fails — the cached release must stay visible and be flagged.
	m.applyFetchResult(0, model.RepositoryResult{
		Repository: repo,
		Err:        errors.New("dial tcp: no route"),
	})

	row := m.results[0]
	if !row.Stale || !row.Cached {
		t.Errorf("row not flagged stale/cached: %+v", row)
	}

	if row.Release.Tag != "v1.0.0" {
		t.Errorf("cached release lost: %+v", row.Release)
	}

	if row.FetchErr == nil {
		t.Error("FetchErr not recorded on stale row")
	}

	// The cache must remember the failure.
	entry, ok := c.Get(repo.Key())
	if !ok {
		t.Fatal("cache entry vanished")
	}

	if entry.Err == "" || entry.Release.Tag != "v1.0.0" {
		t.Errorf("cache entry wrong: %+v", entry)
	}

	if !entry.FetchedAt.Equal(old) {
		t.Error("stale entry FetchedAt was overwritten")
	}
}

func TestApplyFetchResultFreshFlag(t *testing.T) {
	dir := t.TempDir()

	repo := model.Repository{Provider: "github", Owner: "o", Name: "r"}
	c := cache.New(filepath.Join(dir, "cache.json"))

	if err := c.Set(repo.Key(), cache.Entry{
		Release: model.Release{
			Repository:  repo,
			Tag:         "v1.0.0",
			PublishedAt: time.Now().Add(-48 * time.Hour),
		},
		FetchedAt: time.Now().Add(-24 * time.Hour),
	}); err != nil {
		t.Fatalf("seed cache: %v", err)
	}

	m := New(nil, []model.Repository{repo}, c, dir)

	m.applyFetchResult(0, model.RepositoryResult{
		Repository: repo,
		Release: model.Release{
			Repository:  repo,
			Tag:         "v1.1.0",
			PublishedAt: time.Now().Add(-1 * time.Hour),
		},
	})

	row := m.results[0]
	if !row.Fresh {
		t.Error("newer release not flagged Fresh")
	}

	if row.Stale || row.Cached {
		t.Errorf("successful fetch marked cached/stale: %+v", row)
	}

	entry, _ := c.Get(repo.Key())
	if entry.Release.Tag != "v1.1.0" || entry.Err != "" {
		t.Errorf("cache not updated with new release: %+v", entry)
	}
}

func TestStaleGenerationResultsDropped(t *testing.T) {
	repo := model.Repository{Provider: "github", Owner: "o", Name: "r"}
	m := newTestModel(t, []model.Repository{repo})
	m.fetchGen = 2

	m.Update(repositoryResultMsg{
		gen: 1, // belongs to an older, cancelled fetch
		result: model.RepositoryResult{
			Repository: repo,
			Release: model.Release{
				Repository: repo,
				Tag:        "v0.9.0",
			},
		},
		index: 0,
	})

	if m.results[0].Release.Tag == "v0.9.0" {
		t.Error("result of an old fetch generation was applied")
	}
}

// TestSnapshot dumps the rendered views as plain text so layout changes can
// be reviewed by eye. Enable with SNAPSHOT_DIR=/some/dir go test -run TestSnapshot.
func TestSnapshot(t *testing.T) {
	dir := os.Getenv("SNAPSHOT_DIR")
	if dir == "" {
		t.Skip("SNAPSHOT_DIR not set")
	}

	if err := os.MkdirAll(dir, 0o755); err != nil {
		t.Fatal(err)
	}

	m := newTestModel(t, []model.Repository{
		{Provider: "github", Owner: "charmbracelet", Name: "bubbletea"},
		{Provider: "github", Owner: "golang", Name: "go"},
		{Provider: "gitlab", Owner: "gitlab-org", Name: "gitlab"},
		{Provider: "github", Owner: "pending", Name: "repo"},
	})
	m.results = sampleResults()
	m.resize(80, 24)
	m.resizeTable()
	m.rebuildTable()
	m.loading = false
	m.lastRefresh = time.Now().Add(-5 * time.Minute)

	rendered, err := renderReleaseNotes(m.results[0].Release, m.innerWidth(), false)
	if err != nil {
		t.Fatal(err)
	}

	releaseModel := m
	releaseModel.showRelease = true
	releaseModel.currentRelease = m.results[0].Release
	releaseModel.releaseMarkdown = rendered
	releaseModel.releaseScroll = 3

	assetModel := m
	assetModel.showAssets = true
	assetModel.selectedIndex = 0
	assetModel.assetCursor = 1
	assetModel.downloading = true
	assetModel.downloaded = 3670016
	assetModel.downloadTotal = 6291456

	loadingModel := m
	loadingModel.loading = true
	loadingModel.cacheTime = time.Now().Add(-2 * time.Hour)

	snaps := map[string]tea.View{
		"main":    m.View(),
		"release": releaseModel.View(),
		"assets":  assetModel.View(),
		"loading": loadingModel.View(),
	}

	for name, view := range snaps {
		path := filepath.Join(dir, name+".txt")
		if err := os.WriteFile(path, []byte(ansi.Strip(view.Content)), 0o644); err != nil {
			t.Fatal(err)
		}

		fmt.Fprintf(os.Stderr, "wrote %s\n", path)
	}
}
