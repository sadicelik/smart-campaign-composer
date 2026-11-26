package content

import (
	"strings"
	"testing"
)

func TestEncoding(t *testing.T) {
	cases := []struct {
		in       string
		enc      string
		segments int
	}{
		{"Merhaba", "GSM-7", 1},
		{"Şule", "UCS-2", 1},
		{"", "GSM-7", 0},
		{strings.Repeat("a", 160), "GSM-7", 1},
		{strings.Repeat("a", 161), "GSM-7", 2},
		{strings.Repeat("a", 159) + "€", "GSM-7", 2}, // € is an extension char: counts 2
		{strings.Repeat("ş", 70), "UCS-2", 1},
		{strings.Repeat("ş", 71), "UCS-2", 2},
		{strings.Repeat("ş", 134), "UCS-2", 2},
		{strings.Repeat("ş", 135), "UCS-2", 3},
		{"Hi 🛒", "UCS-2", 1},
		{"ç is GSM? no: Ç is", "UCS-2", 1}, // GSM-7 has Ç but not ç
		{"Ç ö ü é", "GSM-7", 1},
	}
	for _, c := range cases {
		enc, seg := Encoding(c.in)
		if enc != c.enc || seg != c.segments {
			t.Errorf("Encoding(%q) = %s,%d want %s,%d", c.in, enc, seg, c.enc, c.segments)
		}
	}
}
