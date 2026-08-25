package httpx

import (
	"regexp"
	"strings"
)

// emailRe is a deliberately pragmatic check (shape, not deliverability);
// addresses are normalized to lowercase before validation and storage.
var emailRe = regexp.MustCompile(`^[^\s@]+@[^\s@]+\.[^\s@]+$`)

// NormalizeEmail trims and lowercases an email address.
func NormalizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

// IsValidEmail reports whether s looks like an email address.
func IsValidEmail(s string) bool {
	return emailRe.MatchString(s)
}
