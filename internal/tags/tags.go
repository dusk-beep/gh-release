// Package tags picks the newest tag from a list of tag names.
//
// Provider tag endpoints either give no ordering guarantee (GitHub) or
// return an order that does not follow versions (Forgejo/Gitea), so tag
// names are compared here instead of trusting the response order.
package tags

import (
	"strconv"
	"strings"
	"unicode"
)

// Latest returns the tag that most likely represents the newest version.
//
// Version-shaped tags ("1.2.3", "v2.10.0") are compared numerically and
// always win over non-version names ("nightly", "latest"), which keep their
// relative order. Tags that compare equal keep the first occurrence.
// Returns "" for an empty list.
func Latest(names []string) string {
	if len(names) == 0 {
		return ""
	}

	best := names[0]

	for _, name := range names[1:] {
		if versioned(name) != versioned(best) {
			if versioned(name) {
				best = name
			}

			continue
		}

		if versioned(name) && compare(normalize(name), normalize(best)) > 0 {
			best = name
		}
	}

	return best
}

// normalize strips the common "v" prefix and build metadata so that
// "v1.2.3" and "1.2.3" compare equal.
func normalize(name string) string {
	if len(name) > 1 && (name[0] == 'v' || name[0] == 'V') {
		name = name[1:]
	}

	if i := strings.IndexByte(name, '+'); i >= 0 {
		name = name[:i]
	}

	return name
}

// versioned reports whether a tag looks like a version: it must contain
// at least one digit somewhere (covers "1.2.3", "v1-rc1", "release-3.27.4"
// but not "nightly" or "latest").
func versioned(name string) bool {
	return strings.IndexFunc(normalize(name), unicode.IsDigit) >= 0
}

// splitPrerelease separates "1.2.3-rc1" into "1.2.3" and "rc1".
func splitPrerelease(v string) (string, string) {
	if before, after, ok := strings.Cut(v, "-"); ok {
		return before, after
	}

	return v, ""
}

// compare orders two normalized versions: by core version first, then by
// prerelease (a release beats a prerelease of the same core version).
func compare(a, b string) int {
	aCore, aPre := splitPrerelease(a)
	bCore, bPre := splitPrerelease(b)

	if c := compareCore(aCore, bCore); c != 0 {
		return c
	}

	if aPre == "" && bPre == "" {
		return 0
	}

	if aPre == "" {
		return 1
	}

	if bPre == "" {
		return -1
	}

	return comparePrerelease(aPre, bPre)
}

// compareCore compares dot-separated segments. Missing segments count as
// zero ("1.2" < "1.2.1"), numeric segments beat non-numeric ones and
// equal-shaped prefixes work too ("release-3.27" vs "release-3.27").
func compareCore(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")

	for i := range max(len(as), len(bs)) {
		c := compareSegment(segment(as, i), segment(bs, i))
		if c != 0 {
			return c
		}
	}

	return 0
}

func segment(parts []string, i int) string {
	if i < len(parts) {
		return parts[i]
	}

	return "0"
}

func compareSegment(a, b string) int {
	an, aerr := strconv.Atoi(a)
	bn, berr := strconv.Atoi(b)

	switch {
	case aerr == nil && berr == nil:
		return sign(an - bn)

	case aerr == nil:
		return 1

	case berr == nil:
		return -1

	default:
		return strings.Compare(a, b)
	}
}

// comparePrerelease orders prerelease identifiers dot-separated the way
// semver does: numerically when both are numeric, numeric identifiers
// rank below alphanumeric ones, then naturally ("rc10" after "rc2").
func comparePrerelease(a, b string) int {
	as := strings.Split(a, ".")
	bs := strings.Split(b, ".")

	for i := range max(len(as), len(bs)) {
		if i == len(as) {
			return -1
		}

		if i == len(bs) {
			return 1
		}

		if c := compareIdentifier(as[i], bs[i]); c != 0 {
			return c
		}
	}

	return 0
}

func compareIdentifier(a, b string) int {
	an, aerr := strconv.Atoi(a)
	bn, berr := strconv.Atoi(b)

	switch {
	case aerr == nil && berr == nil:
		return sign(an - bn)

	case aerr == nil:
		return -1

	case berr == nil:
		return 1

	default:
		return compareNatural(a, b)
	}
}

// compareNatural orders alphanumeric identifiers by their letter prefix
// first and trailing digits numerically, so "rc2" < "rc10".
func compareNatural(a, b string) int {
	aPrefix, aNum := splitNatural(a)
	bPrefix, bNum := splitNatural(b)

	if c := strings.Compare(aPrefix, bPrefix); c != 0 {
		return c
	}

	if aNum != bNum {
		return sign(aNum - bNum)
	}

	return strings.Compare(a, b)
}

// splitNatural splits "rc10" into "rc" and 10. Identifiers without
// trailing digits get -1 so that "rc" < "rc1".
func splitNatural(s string) (string, int) {
	i := len(s)

	for i > 0 && unicode.IsDigit(rune(s[i-1])) {
		i--
	}

	if i == len(s) {
		return s, -1
	}

	n, err := strconv.Atoi(s[i:])
	if err != nil {
		return s, -1
	}

	return s[:i], n
}

func sign(n int) int {
	switch {
	case n > 0:
		return 1

	case n < 0:
		return -1

	default:
		return 0
	}
}
