package ctypes

import (
	"path/filepath"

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
