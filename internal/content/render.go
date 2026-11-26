package content

import (
	"regexp"
	"slices"
	"strings"
	"unicode/utf8"
)

// Allowed placeholders. Anything else in {{...}} is rejected by Validate.
var Allowed = []string{"first_name", "city"}

var tokenRe = regexp.MustCompile(`\{\{([a-z_]+)\}\}`)

// Placeholders returns the distinct {{name}} tokens in order of appearance.
// malformed is true when braces remain that are not a well-formed token.
func Placeholders(s string) (names []string, malformed bool) {
	for _, m := range tokenRe.FindAllStringSubmatch(s, -1) {
		if !slices.Contains(names, m[1]) {
			names = append(names, m[1])
		}
	}
	rest := tokenRe.ReplaceAllString(s, "")
	return names, strings.ContainsAny(rest, "{}")
}

func Render(tpl string, vals map[string]string) string {
	return tokenRe.ReplaceAllStringFunc(tpl, func(tok string) string {
		return vals[tok[2:len(tok)-2]]
	})
}

// expandedLen is the rune length of tpl after replacing each token with its longest value.
func expandedLen(tpl string, longest Longest) int {
	n := utf8.RuneCountInString(tpl)
	for _, m := range tokenRe.FindAllStringSubmatch(tpl, -1) {
		n += longest[m[1]] - utf8.RuneCountInString(m[0])
	}
	return n
}
