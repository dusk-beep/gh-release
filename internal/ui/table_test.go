package ui

import (
	"strings"
	"testing"

	"gh-release/internal/model"
)

func TestReleaseStatusTag(t *testing.T) {
	if got := releaseStatus(model.Release{FromTag: true}); !strings.Contains(got, "tag") {
		t.Errorf("releaseStatus(FromTag) = %q, want it to say tag", got)
	}

	if got := releaseStatus(model.Release{}); !strings.Contains(got, "release") {
		t.Errorf("releaseStatus() = %q, want it to say release", got)
	}

	if got := releaseStatus(model.Release{Prerelease: true}); !strings.Contains(got, "pre-release") {
		t.Errorf("releaseStatus(Prerelease) = %q, want pre-release", got)
	}

	if got := releaseStatus(model.Release{Draft: true}); !strings.Contains(got, "draft") {
		t.Errorf("releaseStatus(Draft) = %q, want draft", got)
	}
}
