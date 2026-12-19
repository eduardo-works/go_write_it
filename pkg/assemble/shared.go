package assemble

import (
	"errors"
	"path/filepath"
	"strings"
	"unicode"
	"unicode/utf8"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

func readManuscript(
	p ctypes.Project,
	asmb *ctypes.Assemble,
	mscp ctypes.Manuscript,
) error {
	content, err := files.ReadFile(mscp.FullPath)
	if err != nil {
		return err
	}

	asmb.Chapters++
	asmb.Words += countWords(content)
	asmb.CharsWithSpaces += countCharsWithSpaces(content)
	asmb.CharsWithoutSpaces += countCharsWithoutSpaces(content)

	content = adjustHeadersManuscript(p, content)
	content = replaceAll(content)

	asmb.Assembled += content + ctypes.ParagraphBreak

	return nil
}

func readPart(asmb *ctypes.Assemble, context string, part int) error {
	file := filepath.Join(context, layout.Get(layout.FILEPart, part))

	content, err := files.ReadFile(file)
	if err != nil {
		return err
	}

	content = adjustHeadersPart(content)
	content = replaceAll(content)

	asmb.Assembled += content + ctypes.ParagraphBreak

	return nil
}

// countWords returns the number of whitespace-separated words.
func countWords(content string) int {
	return len(strings.Fields(content))
}

// countCharsWithSpaces counts all Unicode characters.
func countCharsWithSpaces(content string) int {
	return utf8.RuneCountInString(content)
}

// countCharsWithoutSpaces counts Unicode characters,
// excluding whitespace.
func countCharsWithoutSpaces(content string) int {
	count := 0

	for _, char := range content {
		if !unicode.IsSpace(char) {
			count++
		}
	}

	return count
}

// assembleContext appends the latest version of each manuscript
// in the given context and accumulates its statistics.
func assembleContext(p ctypes.Project, asmb *ctypes.Assemble, context string) error {
	manuscripts, err := sqldb.GetLatestManuscriptsByContext(filepath.Base(context))
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return nil
		}

		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve manuscripts.")
		return errs.ErrOpPAssemble
	}

	for _, mscp := range manuscripts {
		if err := readManuscript(p, asmb, mscp); err != nil {
			return err
		}
	}

	return nil
}

// adjustHeadersPart increases all heading levels by one.
func adjustHeadersPart(content string) string {
	return adjustHeaders(content, 1)
}

// adjustHeadersManuscript increases heading levels according
// to the project type.
func adjustHeadersManuscript(p ctypes.Project, content string) string {
	if !p.ProjectType.IsParted() {
		return adjustHeaders(content, 1)
	}

	return adjustHeaders(content, 2)
}

// adjustHeaders increases Markdown heading levels by the
// specified number of levels.
func adjustHeaders(content string, levels int) string {
	lines := strings.Split(content, ctypes.LineBreak)
	prefix := strings.Repeat("#", levels)

	for i, line := range lines {
		if !strings.HasPrefix(line, "#") {
			continue
		}

		heading := strings.TrimLeft(line, "#")

		if !strings.HasPrefix(heading, " ") {
			continue
		}

		lines[i] = prefix + line
	}

	return strings.Join(lines, ctypes.LineBreak)
}
