package audience

import (
	"strings"
	"unicode"
)

// FoldTR normalizes text for matching Turkish place names. It lowercases,
// trims, collapses spaces and maps İ/I/ı/i to "i", because marketers often type
// "Istanbul" for "İstanbul", and Go's strings.ToLower("İ") yields "i̇" (two runes).
// Other Turkish letters (ğ, ş, ç, ö, ü) are kept: "Muğla" and "Mugla" stay distinct.
func FoldTR(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	return strings.Map(func(r rune) rune {
		switch r {
		case 'İ', 'I', 'ı':
			return 'i'
		}
		return unicode.ToLower(r)
	}, s)
}
