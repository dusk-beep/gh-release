package ui

import (
	"context"
	"time"

	"charm.land/bubbles/v2/spinner"
	"charm.land/bubbles/v2/table"

	"gh-release/internal/cache"
	"gh-release/internal/downloader"
	"gh-release/internal/model"
	"gh-release/internal/service"
)

type Model struct {
	fetchCtx     context.Context
	service      *service.Service
	fetchCancel  context.CancelFunc
	fetchResults <-chan service.Result

	// fetchGen increments on every fetch run. Results carry the
	// generation they belong to, so a slow fetch can never overwrite
	// rows of a newer one.
	fetchGen int

	currentRelease  model.Release
	currentStale    bool
	releaseMarkdown string
	repos           []model.Repository

	results []model.RepositoryResult

	displayOrder []int

	lastRefresh time.Time
	cacheTime   time.Time // newest successful fetch stored in the cache

	cache *cache.Cache

	spinner spinner.Model

	table table.Model

	width  int
	height int

	releaseScroll int

	loading    bool
	downloader *downloader.Downloader
	status     string

	showAssets      bool
	assetCursor     int
	assetScroll     int
	assetListHeight int
	selectedIndex   int

	downloaded    int
	downloadTotal int
	downloading   bool
	downloadCh    chan downloadEvent

	showRelease bool
}

// New builds the model. cache may be nil (no persistence); downloadDir
// is where release assets are saved.
func New(
	svc *service.Service,
	repos []model.Repository,
	c *cache.Cache,
	downloadDir string,
) Model {
	results := make([]model.RepositoryResult, len(repos))
	cached := 0

	for i, repo := range repos {
		results[i] = model.RepositoryResult{
			Repository: repo,
		}

		// Seed the row from the cache. Entries with an error but no
		// release stay pending — the fetch that just started will fill
		// them or error again.
		if entry, ok := c.Get(repo.Key()); ok && entry.Release.Tag != "" {
			results[i].Release = entry.Release
			results[i].Cached = true
			results[i].Stale = entry.Err != ""

			if results[i].Stale {
				results[i].FetchErr = errorString(entry.Err)
			}

			cached++
		}
	}

	if cached > 0 {
		c.Prune(keepKeys(repos))
	}

	return Model{
		service:         svc,
		repos:           repos,
		results:         results,
		cache:           c,
		cacheTime:       c.LatestFetchedAt(),
		table:           newTable(),
		spinner:         spinner.New(),
		downloader:      downloader.New(downloadDir),
		loading:         true,
		assetListHeight: 10,
	}
}

func keepKeys(repos []model.Repository) map[string]bool {
	keep := make(map[string]bool, len(repos))

	for _, repo := range repos {
		keep[repo.Key()] = true
	}

	return keep
}

// cachedError wraps an error string stored in the cache.
type cachedError string

func (e cachedError) Error() string { return string(e) }

func errorString(s string) error {
	if s == "" {
		return nil
	}

	return cachedError(s)
}

func (m Model) frameWidth() int {
	return max(60, m.width)
}

func (m Model) innerWidth() int {
	return m.frameWidth() - 4
}
