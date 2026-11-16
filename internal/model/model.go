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
}

type RepositoryResult struct {
	Err        error
	Repository Repository
	Release    Release
}
