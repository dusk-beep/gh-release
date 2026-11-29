package model

import "time"

type Repository struct {
	Provider string
	Host     string
	Owner    string
	Name     string
}

func (r Repository) FullName() string {
	return r.Owner + "/" + r.Name
}

func (r Repository) Key() string {
	host := r.Host
	if host == "" {
		host = r.Provider
	}

	return host + "/" + r.Owner + "/" + r.Name
}

func (r Repository) URL() string {
	host := r.Host
	if host == "" {
		switch r.Provider {
		case "github":
			host = "github.com"
		case "gitlab":
			host = "gitlab.com"
		default:
			host = r.Provider
		}
	}

	return "https://" + host + "/" + r.Owner + "/" + r.Name
}

type Asset struct {
	ID          string
	Name        string
	URL         string
	DownloadURL string
	ContentType string
	Size        int
}

type Release struct {
	PublishedAt time.Time
	CreatedAt   time.Time
	Repository  Repository
	ID          string
	Tag         string
	Name        string
	Body        string
	URL         string
	Assets      []Asset
	Prerelease  bool
	Draft       bool

	// FromTag marks results built from a repository tag instead of a
	// release. Providers return this fallback when a repository has no
	// releases, so the UI can label the row as a tag.
	FromTag bool
}

type RepositoryResult struct {
	Err        error
	Repository Repository
	Release    Release

	// Cache state, filled by the UI layer:
	//
	//   - Cached: the row is currently showing data loaded from the cache
	//     (fresh fetch still pending).
	//   - Stale: the last fetch failed and the row shows the previously
	//     cached release, so the user knows the data is not current.
	//     FetchErr holds the error that caused the staleness.
	//   - Fresh: the fetched release is newer than the cached one — used
	//     to highlight rows with new releases.
	Cached   bool
	Stale    bool
	Fresh    bool
	FetchErr error
}
