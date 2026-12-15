package manuscript

import (
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
)

// Write creates the manuscript file with its initial content.
func Write(m ctypes.Manuscript) error {
	content := "# " + m.Title + ctypes.ParagraphBreak

	if err := files.WriteFile(m.FullPath, content); err != nil {
		return errs.ErrFileManuscript
	}

	return nil
}

// Version creates a new version of an existing manuscript.
func Version(m ctypes.Manuscript, title string) (ctypes.Manuscript, error) {
	content, err := files.ReadFile(m.FullPath)
	if err != nil {
		return m, errs.ErrFileManuscript
	}

	m.ID = 0
	m.Version++
	m.CreatedAt = ""
	m.UpdatedAt = ""

	title = strings.TrimSpace(title)
	if title != "" {
		m.Title = title
		content = replaceTitle(content, title)
	}

	if err := resolver.ResolveManuscriptPaths(&m); err != nil {
		return m, errs.ErrFileManuscript
	}

	if err := files.WriteFile(m.FullPath, content); err != nil {
		return m, errs.ErrFileManuscript
	}

	return m, nil
}

// InsertRename prepares and writes a manuscript with an incremented index.
func InsertRename(m ctypes.Manuscript) (*ctypes.Manuscript, error) {
	renamed := m
	renamed.Index += 10

	if err := resolver.ResolveManuscriptPaths(&renamed); err != nil {
		return nil, errs.ErrFileManuscript
	}

	content, err := files.ReadFile(m.FullPath)
	if err != nil {
		return nil, errs.ErrFileManuscript
	}

	if err := files.WriteFile(renamed.FullPath, content); err != nil {
		return nil, errs.ErrFileManuscript
	}

	return &renamed, nil
}

func replaceTitle(content, title string) string {
	lines := strings.SplitN(content, ctypes.LineBreak, 2)

	if strings.HasPrefix(lines[0], "# ") {
		lines[0] = "# " + title

		return strings.Join(lines, ctypes.LineBreak)
	}

	return "# " + title + ctypes.ParagraphBreak + content
}
