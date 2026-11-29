// Package cache persists the latest known release for every tracked
// repository, so the tracker can render instantly at startup and keep
// showing data when a fetch fails.
package cache

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"sync"
	"time"
	"unicode/utf8"

	"gh-release/internal/model"
)

// currentVersion is bumped whenever the on-disk layout changes. A file
// with a different version is discarded instead of migrated.
const currentVersion = 1

// maxBodyBytes caps cached release bodies so one huge changelog can not
// make the cache file slow to load.
const maxBodyBytes = 64 * 1024

// Entry is the cached state of a single repository.
type Entry struct {
	Release   model.Release `json:"release,omitempty"`
	FetchedAt time.Time     `json:"fetched_at"`
	// Err is the last fetch error. Empty on success. A non-empty Err with
	// a populated Release means the row is stale data from an older
	// successful fetch.
	Err string `json:"err,omitempty"`
}

// Cache is the on-disk cache of per-repository results.
type Cache struct {
	mu      sync.Mutex
	path    string
	Version int              `json:"version"`
	Repos   map[string]Entry `json:"repos"`
}

func New(path string) *Cache {
	return &Cache{
		path:    path,
		Version: currentVersion,
		Repos:   make(map[string]Entry),
	}
}

// DefaultPath returns ~/.config/gh-release/cache.json.
func DefaultPath() string {
	home, err := os.UserHomeDir()
	if err != nil {
		return ".config/gh-release/cache.json"
	}

	return filepath.Join(home, ".config", "gh-release", "cache.json")
}

// Load reads the cache from path. A missing, corrupt or version-mismatched
// file yields an empty cache — never a hard failure, the app must always
// start.
func Load(path string) *Cache {
	c := New(path)

	data, err := os.ReadFile(path)
	if err != nil {
		return c
	}

	var loaded Cache
	if err := json.Unmarshal(data, &loaded); err != nil {
		return c
	}

	if loaded.Version != currentVersion || loaded.Repos == nil {
		return c
	}

	c.Repos = loaded.Repos

	return c
}

// Get returns the entry for a repository key (model.Repository.Key()).
// Safe on a nil cache.
func (c *Cache) Get(key string) (Entry, bool) {
	if c == nil {
		return Entry{}, false
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	entry, ok := c.Repos[key]

	return entry, ok
}

// Set stores an entry and persists the cache. Safe on a nil cache.
func (c *Cache) Set(key string, entry Entry) error {
	if c == nil {
		return nil
	}

	entry.Release.Body = truncateBody(entry.Release.Body)

	c.mu.Lock()
	defer c.mu.Unlock()

	c.Repos[key] = entry

	return c.saveLocked()
}

// Prune drops entries for repositories that are no longer tracked.
// Safe on a nil cache.
func (c *Cache) Prune(keep map[string]bool) int {
	if c == nil {
		return 0
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	removed := 0

	for key := range c.Repos {
		if !keep[key] {
			delete(c.Repos, key)
			removed++
		}
	}

	return removed
}

// LatestFetchedAt returns the most recent successful fetch time, used to
// display how old the cached data is.
func (c *Cache) LatestFetchedAt() time.Time {
	if c == nil {
		return time.Time{}
	}

	c.mu.Lock()
	defer c.mu.Unlock()

	var latest time.Time

	for _, entry := range c.Repos {
		if entry.Err != "" {
			continue
		}

		if entry.FetchedAt.After(latest) {
			latest = entry.FetchedAt
		}
	}

	return latest
}

// saveLocked writes the cache atomically: tmp file + rename, so the app
// can be killed mid-write without corrupting the file.
func (c *Cache) saveLocked() error {
	if err := os.MkdirAll(filepath.Dir(c.path), 0o700); err != nil {
		return fmt.Errorf("create cache directory: %w", err)
	}

	data, err := json.MarshalIndent(c, "", "  ")
	if err != nil {
		return fmt.Errorf("encode cache: %w", err)
	}

	tmp := c.path + ".tmp"

	if err := os.WriteFile(tmp, data, 0o600); err != nil {
		return fmt.Errorf("write cache: %w", err)
	}

	if err := os.Rename(tmp, c.path); err != nil {
		return fmt.Errorf("rename cache: %w", err)
	}

	return nil
}

// truncateBody cuts a release body at a rune boundary below maxBodyBytes.
func truncateBody(body string) string {
	if len(body) <= maxBodyBytes {
		return body
	}

	cut := body[:maxBodyBytes]

	// Avoid splitting a UTF-8 sequence in half.
	for len(cut) > 0 && !utf8ValidLast(cut) {
		cut = cut[:len(cut)-1]
	}

	return cut
}

func utf8ValidLast(s string) bool {
	r, size := utf8.DecodeLastRuneInString(s)

	return r != utf8.RuneError || size != 1
}
