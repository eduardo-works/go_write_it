package naming

import (
	"slices"
	"strings"

	"github.com/gosimple/slug"
)

// Slugify generates a slug by removing punctuation and stop words.
// If the resulting slug is empty, it retries without removing stop words.
func Slugify(text string) string {
	text = removePunctuationMarks(text)

	result := slug.Make(removeStopWords(text))
	if result == "" {
		result = slug.Make(text)
	}

	return result
}

// removePunctuationMarks replaces punctuation marks with spaces.
func removePunctuationMarks(text string) string {
	text = strings.TrimSpace(text)

	for _, item := range punctuation {
		text = strings.ReplaceAll(text, item, " ")
	}

	return text
}

// removeStopWords removes Portuguese and English stop words.
func removeStopWords(text string) string {
	var applied []string

	for word := range strings.FieldsSeq(text) {
		normalized := slug.Make(word)

		if slices.Contains(stopWordsEN, normalized) ||
			slices.Contains(stopWordsPT, normalized) {
			continue
		}

		applied = append(applied, word)
	}

	return strings.Join(applied, " ")
}
