package tags

import "testing"

func TestLatest(t *testing.T) {
	tests := []struct {
		name string
		in   []string
		want string
	}{
		{
			name: "empty list",
			in:   []string{},
			want: "",
		},
		{
			name: "single tag",
			in:   []string{"v1.2.3"},
			want: "v1.2.3",
		},
		{
			name: "numeric comparison not lexicographic",
			in:   []string{"v1.2.9", "v1.2.10", "v1.2.3"},
			want: "v1.2.10",
		},
		{
			name: "two digit minor beats one digit",
			in:   []string{"v2.9.0", "v2.10.0"},
			want: "v2.10.0",
		},
		{
			name: "forgejo unordered response",
			in:   []string{"v17.0.2", "v15.0.12", "v17.0.1"},
			want: "v17.0.2",
		},
		{
			name: "release beats prerelease",
			in:   []string{"1.2.3-rc1", "1.2.3"},
			want: "1.2.3",
		},
		{
			name: "prerelease numeric identifiers",
			in:   []string{"1.2.3-rc2", "1.2.3-rc10"},
			want: "1.2.3-rc10",
		},
		{
			name: "dotted prerelease numeric identifiers",
			in:   []string{"v1.0.0-rc.2", "v1.0.0-rc.10"},
			want: "v1.0.0-rc.10",
		},
		{
			name: "dashed version prefix",
			in:   []string{"release-3.27.4", "release-3.27.10"},
			want: "release-3.27.10",
		},
		{
			name: "beta counts up",
			in:   []string{"2.0.0-beta1", "2.0.0-beta2"},
			want: "2.0.0-beta2",
		},
		{
			name: "missing segments count as zero",
			in:   []string{"v1.0", "v1.0.1"},
			want: "v1.0.1",
		},
		{
			name: "versioned beats non-versioned",
			in:   []string{"nightly", "v0.1.0"},
			want: "v0.1.0",
		},
		{
			name: "non-versioned keep input order",
			in:   []string{"nightly", "latest"},
			want: "nightly",
		},
		{
			name: "date scheme",
			in:   []string{"2024.01.15", "2024.02.01"},
			want: "2024.02.01",
		},
		{
			name: "prefixed scheme",
			in:   []string{"release-3.27.4", "release-3.27.10"},
			want: "release-3.27.10",
		},
		{
			name: "order independent",
			in:   []string{"v1.0.0", "v10.0.0", "v2.0.0"},
			want: "v10.0.0",
		},
		{
			name: "v prefix is ignored",
			in:   []string{"1.2.4", "v1.2.4"},
			want: "1.2.4",
		},
		{
			name: "build metadata ignored",
			in:   []string{"v1.0.0+build2", "v1.0.0+build3"},
			want: "v1.0.0+build2",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Latest(tt.in); got != tt.want {
				t.Errorf("Latest(%v) = %q, want %q", tt.in, got, tt.want)
			}
		})
	}
}
