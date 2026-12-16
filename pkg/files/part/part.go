package part

import (
	"fmt"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/naming"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

const (
	Tag               = `:::`
	TagEpigraph       = `PART_EPIGRAPH`
	TagEpigraphAuthor = `PART_EPIGRAPH_AUTHOR`
	TagFormat         = `%s {custom-style="%s"}`
	TagName           = `PART_NAME`
)

// Write creates or overwrites a part file with its title and optional metadata.
func Write(p ctypes.Part) error {
	if err := p.Prepare(); err != nil {
		terminal.Warning("Cannot write part: %v", err)
		return errs.ErrFileManuscript
	}

	file := generateFilePath(p.Folder, p.Part)

	if err := files.OverwriteFile(file, generateContent(p)); err != nil {
		terminal.Error("Failed to write part file %q", file)
		return errs.ErrFileManuscript
	}

	return nil
}

func generateFilePath(folder string, part int) string {
	return filepath.Join(folder, generateName(part))
}

func generateName(part int) string {
	return layout.Get(layout.FILEPart, part)
}

func generateContent(p ctypes.Part) string {
	if p.Title == "" {
		p.Title = layout.Get(layout.OLBLPart) + " " +
			naming.PortugueseNumbersToWords(p.Part)
	}

	content := "# " + p.Title + ctypes.ParagraphBreak

	if p.Name != "" {
		content += formatTag(TagName, p.Name)
	}

	if p.Epigraph != "" {
		content += formatTag(TagEpigraph, p.Epigraph)
	}

	if p.EpigraphAuthor != "" {
		content += formatTag(TagEpigraphAuthor, p.EpigraphAuthor)
	}

	return strings.TrimSpace(content) + ctypes.ParagraphBreak
}

func formatTag(name, value string) string {
	return fmt.Sprintf(TagFormat, Tag, name) +
		ctypes.LineBreak +
		strings.TrimSpace(value) +
		ctypes.LineBreak +
		Tag +
		ctypes.ParagraphBreak
}
