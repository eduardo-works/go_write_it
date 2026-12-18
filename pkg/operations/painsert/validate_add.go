package painsert

import (
	"errors"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/parse"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// prepareParse resolves the given path and prepares the reference data
// for a part insertion operation.
//
// OriginalPath contains the resolved path of the selected folder or
// manuscript, while ContextFolder contains the original part folder.
//
// If the path points to a part folder, the index is set to zero.
// If it points to a registered manuscript, its original index is preserved.
//
// PartPrevious contains the original part number, while Part contains
// the number of the newly inserted part (PartPrevious + 1).
//
// Returns ErrOpPAInsertFailure if the path is invalid or does not
// belong to a valid part.
func prepareParse(path string) (ctypes.OpPartInsertParse, error) {
	err := ensure.IsFolder(&path)

	if err == nil {
		part, err := resolver.ParsePart(path)
		if err != nil || part == 0 {
			terminal.Warning("Not a valid part folder: %q", path)
			return ctypes.OpPartInsertParse{}, errs.ErrOpPAInsertFailure
		}

		return ctypes.OpPartInsertParse{
			IsFolder:      true,
			OriginalPath:  path,
			ContextFolder: path,
			PartPrevious:  part,
			Part:          part + 1,
			Index:         0,
		}, nil
	}

	if !errors.Is(err, errs.ErrEnsureFolder) {
		terminal.Warning("Unable to resolve path: %q", path)
		return ctypes.OpPartInsertParse{}, errs.ErrOpPAInsertFailure
	}

	mscp, err := parse.Manuscript(path)
	if err != nil {
		return ctypes.OpPartInsertParse{}, errs.ErrOpPAInsertFailure
	}

	if !mscp.ProjectType.IsParted() || mscp.Part == 0 {
		terminal.Warning("The manuscript does not belong to a part.")
		return ctypes.OpPartInsertParse{}, errs.ErrOpPAInsertFailure
	}

	return ctypes.OpPartInsertParse{
		IsFolder:      false,
		OriginalPath:  mscp.FullPath,
		ContextFolder: mscp.ContextFolder,
		PartPrevious:  mscp.Part,
		Part:          mscp.Part + 1,
		Index:         mscp.Index,
	}, nil
}

// confirmNotLastIndex ensures that a part is not split after its
// last manuscript index.
//
// Folder-based insertions are exempt from this validation.
//
// Returns ErrOpPAInsertFailure if the selected manuscript has the
// highest index in the part or if the database query fails.
func confirmNotLastIndex(opip ctypes.OpPartInsertParse) error {
	if opip.IsFolder {
		return nil
	}

	context := filepath.Base(opip.ContextFolder)

	mscp, err := sqldb.GetHighestRevision(context, 0)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("Failed to fetch manuscripts from %q", context)
		return errs.ErrOpPAInsertFailure
	}

	if opip.Index == mscp.Index {
		terminal.Warning(
			"Cannot split a part after its last manuscript.\nSelect the part folder instead.",
		)
		return errs.ErrOpPAInsertFailure
	}

	return nil
}
