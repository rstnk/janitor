package janitor

import (
	"strings"
	"unicode"

	"golang.org/x/text/cases"
	"golang.org/x/text/language"
	"golang.org/x/text/unicode/norm"
)

func clean(s string, opts Options) string {
	result := format(s, opts)
	// Joined styles can lose word boundaries ("a b c" becomes "aBC").
	// Unicode casing can expose new ones when a letter has no uppercase
	// equivalent. Reparse the result so checking it gives the same name.
	if result != s && (opts.Case == Camel || opts.Case == Pascal || opts.Unicode) {
		return format(result, opts)
	}
	return result
}

func format(s string, opts Options) string {
	separator := opts.Case.separator()

	var b strings.Builder
	b.Grow(len(s))
	for i, word := range words(s, opts) {
		if i > 0 {
			b.WriteString(separator)
		}
		capitalize := opts.Case == Pascal || (opts.Case == Camel && i > 0)
		for j, r := range word {
			if i == 0 && j == 0 && opts.Case != Lower && opts.Case != Kebab && unicode.IsDigit(r) {
				b.WriteByte('_')
			}
			switch {
			case opts.Case == Constant && opts.Unicode:
				b.WriteRune(r)
			case opts.Case == Constant:
				b.WriteRune(unicode.ToUpper(r))
			case capitalize && j == 0:
				b.WriteRune(unicode.ToTitle(r))
			default:
				b.WriteRune(unicode.ToLower(r))
			}
		}
	}
	result := b.String()
	if opts.Unicode {
		// Full uppercase can expand a single letter, as in Straße -> STRASSE.
		if opts.Case == Constant {
			result = cases.Upper(language.Und).String(result)
		}
		result = norm.NFC.String(result)
	}
	return result
}
