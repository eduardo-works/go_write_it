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
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

const (
	Tag               = `:::`
	TagEpigraph       = `PART_EPIGRAPH`
	TagEpigraphAuthor = `PART_EPIGRAPH_AUTHOR`
	TagFormat         = `%s {custom-style="%s"}`
	TagName           = `PART_NAME`
)

// NewDefault returns a part initialized with its default
// path, title, and sample literary metadata.
func NewDefault(rootFolder string, part int) ctypes.Part {
	return ctypes.Part{
		Folder: filepath.Join(
			rootFolder,
			layout.Get(layout.FLDParted, part),
		),
		Part:           part,
		Title:          generateTitle(part),
		Name:           "Jane Eyre",
		Epigraph:       "I am no bird; and no net ensnares me: I am a free human being with an independent will.",
		EpigraphAuthor: "Charlotte Brontë",
	}
}

// Read retrieves and parses an existing part file.
func Read(folder string) (ctypes.Part, error) {
	part, err := resolver.ParsePart(folder)
	if err != nil || part == 0 {
		return ctypes.Part{}, errs.ErrFileManuscript
	}

	file := generateFilePath(folder, part)

	content, err := files.ReadFile(file)
	if err != nil {
		return ctypes.Part{}, errs.ErrFileManuscript
	}

	p := ParseContent(content)
	p.Folder = folder
	p.Part = part

	return p, nil
}

// Write creates or overwrites a part file with its title
// and optional metadata.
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

// Rename moves an existing part file to a new part,
// preserving its custom title and optional metadata.
func Rename(folder string, newPart int) error {
	p, err := Read(folder)
	if err != nil {
		return errs.ErrFileManuscript
	}

	if p.Part == newPart {
		return nil
	}

	originalPath := generateFilePath(p.Folder, p.Part)

	if p.Title == generateTitle(p.Part) {
		p.Title = ""
	}

	p.Part = newPart
	p.Folder = filepath.Join(
		filepath.Dir(p.Folder),
		layout.Get(layout.FLDParted, newPart),
	)

	if err := Write(p); err != nil {
		return errs.ErrFileManuscript
	}

	if err := files.RemoveFile(originalPath); err != nil {
		return errs.ErrFileManuscript
	}

	return nil
}

// generateFilePath returns the full path of a part file.
func generateFilePath(folder string, part int) string {
	return filepath.Join(folder, generateName(part))
}

// generateName returns the filename for the given part.
func generateName(part int) string {
	return layout.Get(layout.FILEPart, part)
}

// generateTitle returns the default title for the given part.
func generateTitle(part int) string {
	return layout.Get(layout.OLBLPart) + " " +
		naming.PortugueseNumbersToWords(part)
}

// generateContent generates the Markdown content of a part file.
func generateContent(p ctypes.Part) string {
	if p.Title == "" {
		p.Title = generateTitle(p.Part)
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

// formatTag formats a metadata value as a Markdown custom-style block.
func formatTag(name, value string) string {
	return fmt.Sprintf(TagFormat, Tag, name) +
		ctypes.LineBreak +
		strings.TrimSpace(value) +
		ctypes.LineBreak +
		Tag +
		ctypes.ParagraphBreak
}
