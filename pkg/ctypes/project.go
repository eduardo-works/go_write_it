package ctypes

import (
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
)

// Context returns the absolute path to the project's context folder.
func (p Project) Context(part int) (string, error) {
	context := layout.Get(layout.FLDStandalone)

	if p.ProjectType.IsChaptered() {
		context = layout.Get(layout.FLDChaptered)
	}

	if p.ProjectType.IsParted() {
		if part <= 0 {
			return "", errs.ErrEnsurePartsNotZero
		}

		context = layout.Get(layout.FLDParted, part)
	}

	return filepath.Join(string(p.RootFolder), context), nil
}

// PrefillManuscript initializes a manuscript with the project
// properties and the specified context.
func (p Project) PrefillManuscript(part int, title string) (Manuscript, error) {
	manuscript := Manuscript{
		RootFolder:  string(p.RootFolder),
		ProjectType: p.ProjectType,
	}

	if p.ProjectType.IsParted() {
		manuscript.Part = part
	}

	folder, err := p.Context(manuscript.Part)
	if err != nil {
		return manuscript, err
	}

	manuscript.ContextFolder = folder
	manuscript.Context = filepath.Base(folder)
	manuscript.Title = strings.TrimSpace(title)

	return manuscript, nil
}
