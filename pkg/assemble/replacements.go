package assemble

import (
	"fmt"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
)

type replacement struct {
	Identifier string
	Content    string
	Style      string
	IsBlock    bool
}

var divider = replacement{
	Identifier: "***",
	Style:      "WT_DIVIDER",
	Content:    "\\* \\* \\*",
}

var poem = replacement{
	Identifier: "%%%Poem",
	Style:      "WT_POEM",
	IsBlock:    true,
}

var poemEven = replacement{
	Identifier: "%%%PoemEven",
	Style:      "WT_POEM_EVEN",
	IsBlock:    true,
}

var theEnd = replacement{
	Identifier: "%%%TheEnd",
	Style:      "WT_THE_END",
	Content:    "The End",
}

var partName = replacement{
	Identifier: "%%%PartName",
	Style:      "WT_PART_NAME",
	IsBlock:    true,
}

var partEpigraph = replacement{
	Identifier: "%%%PartEpigraph",
	Style:      "WT_PART_EPIGRAPH",
	IsBlock:    true,
}

var partEpigraphAuthor = replacement{
	Identifier: "%%%PartEpigraphAuthor",
	Style:      "WT_PART_EPIGRAPH_AUTHOR",
	IsBlock:    true,
}

// replaceAll applies all supported Markdown replacements.
func replaceAll(content string) string {
	content = replace(content, poem)
	content = replace(content, poemEven)
	content = replace(content, theEnd)
	content = replace(content, partName)
	content = replace(content, partEpigraph)
	content = replace(content, partEpigraphAuthor)

	return replace(content, divider)
}

// replace replaces matching markers with styled Markdown blocks.
func replace(content string, r replacement) string {
	lines := strings.Split(content, ctypes.LineBreak)
	result := make([]string, 0, len(lines))

	for i := 0; i < len(lines); i++ {
		line := strings.TrimSuffix(lines[i], "\r")

		if !strings.EqualFold(line, r.Identifier) {
			result = append(result, lines[i])
			continue
		}

		block := r

		if block.IsBlock {
			start := i + 1

			for i+1 < len(lines) && strings.TrimSpace(lines[i+1]) != "" {
				i++
			}

			if start > i {
				result = append(result, lines[i])
				continue
			}

			block.Content = strings.TrimSpace(
				strings.Join(lines[start:i+1], ctypes.LineBreak),
			)
		}

		result = append(result, styleReplacement(block))
	}

	return strings.Join(result, ctypes.LineBreak)
}

// styleReplacement generates a Markdown block with a custom style.
func styleReplacement(r replacement) string {
	return fmt.Sprintf(
		"::: {custom-style=\"%s\"}\n%s\n:::",
		r.Style,
		r.Content,
	)
}
