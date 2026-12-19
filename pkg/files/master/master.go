package master

import (
	"fmt"
	"path/filepath"
	"strconv"
	"strings"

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

// Write generates and saves the initial master manuscript file.
func Write(p ctypes.Project) error {
	return writeMaster(p, ctypes.Assemble{})
}

// WriteAssembled generates and saves the master manuscript file
// with the assembled content and its statistics.
func WriteAssembled(p ctypes.Project, asmb ctypes.Assemble) error {
	return writeMaster(p, asmb)
}

// writeMaster generates and saves the master manuscript file.
func writeMaster(p ctypes.Project, asmb ctypes.Assemble) error {
	replacer := strings.NewReplacer(
		"%title%", p.Title,
		"%author_info%", generateAuthorInfo(p, asmb),
	)

	header := replacer.Replace(headerTemplate)

	master := strings.TrimSpace(header) + ctypes.ParagraphBreak

	if asmb.Assembled != "" {
		master += strings.TrimSpace(asmb.Assembled) + ctypes.ParagraphBreak
	}

	path := filepath.Join(string(p.RootFolder), "master.md")

	if err := files.OverwriteFile(path, master); err != nil {
		return errs.ErrFileMaster
	}

	return nil
}

// generateAuthorInfo generates the Markdown author information block,
// omitting empty optional fields and zero manuscript statistics.
func generateAuthorInfo(p ctypes.Project, asmb ctypes.Assemble) string {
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

	if asmb.Words > 0 {
		info[layout.LBLWords] = formatNumber(asmb.Words)
	}

	if asmb.CharsWithSpaces > 0 {
		info[layout.LBLCharacters] = formatNumber(asmb.CharsWithSpaces)
	}

	if asmb.CharsWithoutSpaces > 0 {
		info[layout.LBLCharactersWithoutSpace] = formatNumber(asmb.CharsWithoutSpaces)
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

// formatNumber formats an integer using spaces as thousands separators.
func formatNumber(number int) string {
	value := strconv.Itoa(number)

	for i := len(value) - 3; i > 0; i -= 3 {
		value = value[:i] + " " + value[i:]
	}

	return value
}
