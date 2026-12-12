package master

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/layout"
)

const headerTemplate = `
# %title%

::: {custom-style="WT_AUTHOR_INFO"}
%author_info%
:::
`

// Write generates and saves the master manuscript file.
func Write(p ctypes.Project) error {
	content := ""

	replacer := strings.NewReplacer(
		"%title%", p.Title,
		"%author_info%", generateAuthorInfo(p, content),
	)

	header := replacer.Replace(headerTemplate)

	master := strings.TrimSpace(header) + ctypes.ParagraphBreak

	if content != "" {
		master += strings.TrimSpace(content) + ctypes.ParagraphBreak
	}

	path := filepath.Join(string(p.RootFolder), "master.md")

	if err := files.OverwriteFile(path, master); err != nil {
		return errs.ErrFileMaster
	}

	return nil
}

// generateAuthorInfo generates the Markdown author information block,
// omitting empty optional fields and zero manuscript statistics.
func generateAuthorInfo(p ctypes.Project, content string) string {
	info := map[layout.Key]string{
		layout.LBLAuthor: p.Author,
	}

	if p.Email != "" {
		info[layout.LBLEmail] = p.Email
	}

	if p.Phone != "" {
		info[layout.LBLPhone] = p.Phone
	}

	if p.UpdatedAt != "" {
		info[layout.LBLDate] = p.UpdatedAt
	}

	if count := CountWords(content); count > 0 {
		info[layout.LBLWords] = strconv.Itoa(count)
	}

	if count := CountCharacters(content); count > 0 {
		info[layout.LBLCharacters] = strconv.Itoa(count)
	}

	if count := CountCharactersWithoutSpace(content); count > 0 {
		info[layout.LBLCharactersWithoutSpace] = strconv.Itoa(count)
	}

	keys := []layout.Key{
		layout.LBLAuthor,
		layout.LBLEmail,
		layout.LBLPhone,
		layout.LBLDate,
		layout.LBLWords,
		layout.LBLCharacters,
		layout.LBLCharactersWithoutSpace,
	}

	var lines []string

	for _, key := range keys {
		value, exists := info[key]

		if !exists {
			continue
		}

		lines = append(lines, fmt.Sprintf(
			"%s: %s",
			layout.Get(key),
			value,
		))
	}

	return strings.Join(lines, ctypes.ParagraphBreak)
}

// countWords returns the number of whitespace-separated words.
func CountWords(content string) int {
	return len(strings.Fields(content))
}

// countCharacters returns the number of Unicode code points.
func CountCharacters(content string) int {
	return utf8.RuneCountInString(content)
}

// countCharactersWithoutSpace counts characters excluding whitespace.
func CountCharactersWithoutSpace(content string) int {
	count := 0

	for _, char := range content {
		if !unicode.IsSpace(char) {
			count++
		}
	}

	return count
}
