package orgs

import (
	"strings"
	"unicode"
)

// slugify converts an organization name to a URL slug: lowercased, letters
// and digits kept, every other run of characters collapsed to a single
// hyphen, hyphens trimmed from both ends.
func slugify(s string) string {
	var b strings.Builder
	prevDash := true // suppresses a leading hyphen
	for _, r := range strings.ToLower(s) {
		switch {
		case unicode.IsLetter(r) || unicode.IsDigit(r):
			b.WriteRune(r)
			prevDash = false
		case !prevDash:
			b.WriteByte('-')
			prevDash = true
		}
	}
	return strings.TrimSuffix(b.String(), "-")
}
