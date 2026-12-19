package assemble

import (
	"errors"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// assembleStandalone assembles the latest version of
// the manuscript in a standalone project.
func assembleStandalone(p ctypes.Project) (*ctypes.Assemble, error) {
	if !p.ProjectType.IsStandalone() {
		return nil, errs.ErrNotApplicable
	}

	context, err := p.Context(0)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve context.")
		return nil, errs.ErrOpPAssemble
	}

	mscp, err := sqldb.GetLatestManuscript(filepath.Base(context), 0)
	if err != nil {
		if errors.Is(err, errs.ErrManuscriptNotFound) {
			terminal.Warning("Project does not have any manuscripts.")
			return nil, errs.ErrNotApplicable
		}

		terminal.Debug("%v", err)
		return nil, err
	}

	asmb := ctypes.Assemble{}

	if err := readManuscript(p, &asmb, mscp); err != nil {
		return nil, err
	}

	asmb.Assembled = adjustHeadersManuscript(p, asmb.Assembled)
	asmb.Chapters = 0

	return &asmb, nil
}
