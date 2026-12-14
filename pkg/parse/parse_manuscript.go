package parse

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Manuscript resolves a registered manuscript from its file path.
func Manuscript(path string) (*ctypes.Manuscript, error) {
	if err := ensure.IsFile(&path); err != nil {
		terminal.Error("Not a valid manuscript: %q", path)
		return nil, errs.ErrParse
	}

	rootFolder := ctypes.RootFolder(path)

	if err := rootFolder.Resolve(); err != nil {
		return nil, errs.ErrParse
	}

	relativePath, err := rootFolder.Relative(path)
	if err != nil {
		return nil, errs.ErrParse
	}

	sqldb.Connect(string(rootFolder))

	m, err := sqldb.GetManuscriptFromRelativePath(relativePath)
	if err != nil {
		if errors.Is(err, errs.ErrManuscriptNotFound) {
			terminal.Warning("Manuscript is not registered: %q", relativePath)
			return nil, errs.ErrParse
		}

		terminal.Debug("%v", err)
		terminal.Error("Unable to retrieve manuscript: %q", relativePath)

		return nil, errs.ErrParse
	}

	return &m, nil
}
