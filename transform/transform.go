package transform

import (
	"regexp"
	"strings"
)

var (
	reTrailUS = regexp.MustCompile(`_+$`)
	reSpecial = regexp.MustCompile(`[^a-zA-Z0-9]+`)
)

// Clean returns s with all the transformations applied.
func Clean(s string) string {
	s = Lower(s)
	s = Trim(s)
	s = BoundaryUnderscore(s)
	s = ReplaceSpecial(s)
	s = StripTrailingUnderscore(s)
	s = PrependUnderscore(s)
	return s
}

// Trim is a wrapper around strings.TrimSpace.
// It return s with leading and trailing spaces removed.
func Trim(s string) string {
	return strings.TrimSpace(s)
}

// Lower is a wrapper around strings.ToLower.
// It returns s with all Unicode letters mapped to their lower case.
func Lower(s string) string {
	return strings.ToLower(s)
}

// ReplaceSpecial returns s with non-alphanumeric characters
// replaced with a single underscore.
func ReplaceSpecial(s string) string {
	return reSpecial.ReplaceAllString(s, "_")
}

// StripTrailingUnderscore returns s with the trailing
// underscores removed.
func StripTrailingUnderscore(s string) string {
	return reTrailUS.ReplaceAllString(s, "")
}

// PrependUnderscore returns s with a prepended underscore
// if s starts with a digit.
func PrependUnderscore(s string) string {
	if len(s) > 0 && isDigit(s[0]) {
		return "_" + s
	}
	return s
}

// BoundaryUnderscore returns s with underscore added between
// adjacent numeric and alpha characters in either order.
// It only recognizes ASCII lowercase letters, so s should
// already be lowercased (as Clean does) before calling this.
func BoundaryUnderscore(s string) string {
	// Return as-is if the string is too short to have a boundary
	if len(s) < 2 {
		return s
	}

	var b strings.Builder

	// Seed the builder with the first byte
	b.WriteByte(s[0])

	// Walk the string from the second byte to the end
	for i := 1; i < len(s); i++ {
		prev := s[i-1] // previous byte
		curr := s[i]   // current byte

		// Check for a boundary:
		// - letter followed by digit, or
		// - digit followed by letter
		if (isLowerLetter(prev) && isDigit(curr)) ||
			(isDigit(prev) && isLowerLetter(curr)) {
			// Insert underscore between prev and curr
			b.WriteByte('_')
		}

		// Always write the current byte.
		b.WriteByte(curr)
	}

	// Return the accumulated result.
	return b.String()
}

// isLowerLetter reports whether c is in 'a-z'.
// Note: byte-based, so it only works for ASCII.
func isLowerLetter(c byte) bool {
	return c >= 'a' && c <= 'z'
}

// isDigit reports whether c is in '0-9'.
func isDigit(c byte) bool {
	return c >= '0' && c <= '9'
}
