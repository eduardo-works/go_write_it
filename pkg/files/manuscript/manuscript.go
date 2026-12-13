package manuscript

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
)

// Write creates the manuscript file with its initial content.
func Write(m ctypes.Manuscript) error {
	content := "# " + m.Title + ctypes.ParagraphBreak

	if err := files.WriteFile(m.FullPath, content); err != nil {
		return errs.ErrFileManuscript
	}

	return nil
}
