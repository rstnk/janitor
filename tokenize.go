package janitor

import (
	"strings"
	"unicode"
	"unicode/utf8"

	"golang.org/x/text/unicode/norm"
)

func words(s string, opts Options) []string {
	if opts.Unicode {
		s = norm.NFC.String(s)
	} else {
		s = foldLatin(s)
	}

	var result []string
	start := 0
	for i, r := range s {
		if unicode.IsLetter(r) || unicode.IsDigit(r) || (opts.Unicode && i > start && unicode.IsMark(r)) {
			continue
		}
		result = splitWords(result, s[start:i], opts.KeepNumbers)
		_, width := utf8.DecodeRuneInString(s[i:])
		start = i + width
	}
	return splitWords(result, s[start:], opts.KeepNumbers)
}

func splitWords(result []string, word string, keepNumbers bool) []string {
	start, previous := 0, -1
	var beforeUpper bool
	var prev rune
	for i, r := range word {
		if unicode.IsMark(r) {
			continue
		}
		if previous >= 0 {
			switch {
			case !keepNumbers && unicode.IsDigit(prev) != unicode.IsDigit(r),
				unicode.IsLower(prev) && unicode.IsUpper(r):
				result = append(result, word[start:i])
				start = i
			case previous > start && unicode.IsUpper(prev) && unicode.IsLower(r):
				// In HTTPResponse, the last capital starts the next word.
				if beforeUpper {
					result = append(result, word[start:previous])
					start = previous
				}
			}
		}
		beforeUpper = unicode.IsUpper(prev)
		previous, prev = i, r
	}
	if start < len(word) {
		result = append(result, word[start:])
	}
	return result
}

// Canonical decomposition leaves some common Latin letters intact.
func foldLatin(s string) string {
	var b strings.Builder
	b.Grow(len(s))
	s = norm.NFD.String(s)
	for i, r := range s {
		if r < unicode.MaxASCII {
			b.WriteRune(r)
		} else if replacement, ok := latinLetters[r]; ok {
			// Titlecase ligatures in words such as Æsir, but preserve ÆTHER.
			if len(replacement) > 1 && unicode.IsUpper(r) {
				next, _ := utf8.DecodeRuneInString(s[i+utf8.RuneLen(r):])
				if unicode.IsLower(next) {
					b.WriteByte(replacement[0])
					b.WriteString(strings.ToLower(replacement[1:]))
					continue
				}
			}
			b.WriteString(replacement)
		} else if !unicode.IsMark(r) {
			b.WriteByte(' ')
		}
	}
	return b.String()
}

var latinLetters = map[rune]string{
	'ß': "ss", 'ẞ': "SS",
	'Æ': "AE", 'æ': "ae",
	'Œ': "OE", 'œ': "oe",
	'Ø': "O", 'ø': "o",
	'Ł': "L", 'ł': "l",
	'Ð': "D", 'ð': "d",
	'Đ': "D", 'đ': "d",
	'Þ': "TH", 'þ': "th",
	'ı': "i",
}
