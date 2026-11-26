package content

import (
	"strings"
	"unicode/utf16"
)

// GSM 03.38 basic table and extension table (extension chars cost 2 septets).
const (
	gsmBasic = "@£$¥èéùìòÇ\nØø\rÅåΔ_ΦΓΛΩΠΨΣΘΞÆæßÉ !\"#¤%&'()*+,-./0123456789:;<=>?" +
		"¡ABCDEFGHIJKLMNOPQRSTUVWXYZÄÖÑÜ§¿abcdefghijklmnopqrstuvwxyzäöñüà"
	gsmExt = "^{}\\[~]|€\f"
)

// Encoding reports how a carrier would encode s and how many SMS segments it costs.
// Shown as info only: the product limit is a literal 160 characters (see DECISIONS.md).
func Encoding(s string) (enc string, segments int) {
	septets := 0
	for _, r := range s {
		switch {
		case strings.ContainsRune(gsmBasic, r):
			septets++
		case strings.ContainsRune(gsmExt, r):
			septets += 2
		default:
			units := len(utf16.Encode([]rune(s)))
			return "UCS-2", parts(units, 70, 67)
		}
	}
	return "GSM-7", parts(septets, 160, 153)
}

func parts(n, single, multi int) int {
	switch {
	case n == 0:
		return 0
	case n <= single:
		return 1
	}
	return (n + multi - 1) / multi
}
