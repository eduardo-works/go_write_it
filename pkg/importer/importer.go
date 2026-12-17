package importer

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/finder"
	"github.com/eduardo-works/go_writeit/pkg/parse"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ImportFromNormalized registers existing normalized manuscript
// files in the project database.
func ImportFromNormalized(p ctypes.Project) error {
	if !preflight.CanImport(p) {
		return errs.ErrImporter
	}

	files := finder.FindManuscripts(p)

	for _, file := range files {
		mscp, err := parse.ManuscriptImport(&file)
		if err != nil {
			terminal.Error("Failed to parse %q", file)
			return errs.ErrImporter
		}

		if filepath.Clean(file) != mscp.FullPath {
			terminal.Error("Manuscript is not normalized: %q", file)
			return errs.ErrImporter
		}

		if err := sqldb.CreateManuscript(*mscp); err != nil {
			terminal.Debug("%v", err)
			terminal.Error("Failed to import %q", file)
			return errs.ErrImporter
		}
	}

	return nil
}
