package ensure

import (
	"strings"
	"unicode"
)

// NormalizeTitle removes unnecessary whitespace and
// capitalizes the first character while preserving
// the author's original capitalization.
func NormalizeTitle(title string) string {
	title = strings.Join(strings.Fields(title), " ")

	if title == "" {
		return ""
	}

	runes := []rune(title)
	runes[0] = unicode.ToUpper(runes[0])

	return string(runes)
}
