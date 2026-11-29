package cache

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"gh-release/internal/model"
)

func sampleEntry(tag string, fetched time.Time) Entry {
	return Entry{
		Release: model.Release{
			Repository:  model.Repository{Provider: "github", Owner: "o", Name: "r"},
			Tag:         tag,
			PublishedAt: fetched.Add(-time.Hour),
			Body:        "notes",
		},
		FetchedAt: fetched,
	}
}

func TestRoundTrip(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.json")

	c := Load(path)
	if got := len(c.Repos); got != 0 {
		t.Fatalf("fresh cache has %d entries, want 0", got)
	}

	key := model.Repository{Provider: "github", Owner: "o", Name: "r"}.Key()
	if err := c.Set(key, sampleEntry("v1.0.0", time.Now())); err != nil {
		t.Fatalf("Set: %v", err)
	}

	loaded := Load(path)
	entry, ok := loaded.Get(key)
	if !ok {
		t.Fatal("entry not found after reload")
	}

	if entry.Release.Tag != "v1.0.0" {
		t.Errorf("tag = %q, want v1.0.0", entry.Release.Tag)
	}

	if entry.FetchedAt.IsZero() {
		t.Error("FetchedAt is zero after reload")
	}
}

func TestCorruptAndVersionMismatch(t *testing.T) {
	dir := t.TempDir()

	corrupt := filepath.Join(dir, "corrupt.json")
	if err := os.WriteFile(corrupt, []byte("{not json"), 0o600); err != nil {
		t.Fatal(err)
	}

	if c := Load(corrupt); len(c.Repos) != 0 {
		t.Error("corrupt cache should yield empty cache")
	}

	mismatch := filepath.Join(dir, "mismatch.json")
	raw, _ := json.Marshal(map[string]any{"version": 99, "repos": map[string]any{}})
	if err := os.WriteFile(mismatch, raw, 0o600); err != nil {
		t.Fatal(err)
	}

	if c := Load(mismatch); len(c.Repos) != 0 {
		t.Error("version mismatch should yield empty cache")
	}
}

func TestAtomicSaveLeavesNoTmpFile(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "cache.json")

	c := Load(path)
	key := model.Repository{Provider: "github", Owner: "o", Name: "r"}.Key()

	if err := c.Set(key, sampleEntry("v1.0.0", time.Now())); err != nil {
		t.Fatalf("Set: %v", err)
	}

	if _, err := os.Stat(path + ".tmp"); !os.IsNotExist(err) {
		t.Error("tmp file was not removed after save")
	}
}

func TestBodyTruncation(t *testing.T) {
	dir := t.TempDir()
	c := Load(filepath.Join(dir, "cache.json"))

	entry := sampleEntry("v1.0.0", time.Now())
	entry.Release.Body = strings.Repeat("x", maxBodyBytes*2)

	key := "github.com/o/r"
	if err := c.Set(key, entry); err != nil {
		t.Fatalf("Set: %v", err)
	}

	stored, _ := c.Get(key)
	if len(stored.Release.Body) > maxBodyBytes {
		t.Errorf("body not truncated: %d bytes", len(stored.Release.Body))
	}
}

func TestPruneAndNilSafety(t *testing.T) {
	c := Load(filepath.Join(t.TempDir(), "cache.json"))
	c.Repos["old/repo"] = Entry{}

	removed := c.Prune(map[string]bool{"keep/me": true})
	if removed != 1 {
		t.Fatalf("Prune removed %d, want 1", removed)
	}

	if _, ok := c.Repos["old/repo"]; ok {
		t.Error("pruned entry still present")
	}

	// A nil cache must be a silent no-op everywhere.
	var nilCache *Cache
	if _, ok := nilCache.Get("x"); ok {
		t.Error("nil Get returned a value")
	}

	if err := nilCache.Set("x", Entry{}); err != nil {
		t.Errorf("nil Set returned error: %v", err)
	}

	if nilCache.LatestFetchedAt().IsZero() != true {
		t.Error("nil LatestFetchedAt should be zero")
	}
}
