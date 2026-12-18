package painsert

import (
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/files/part"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// processRename processes an individual manuscript rename.
func processRename(oipr ctypes.OpInsertPartRename) error {
	original := oipr.Manuscript
	renamed := oipr.ToManuscript()

	originalPart := original.Part

	if oipr.Operation.IsSplit() &&
		original.Part == oipr.Operation.ReferencePart() {
		originalPart = 0
	}

	if err := createFolderIfItDoesNotExist(renamed, originalPart); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if err := manuscript.Rename(original, renamed); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if err := sqldb.UpdateManuscriptRename(renamed); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	hasManuscripts, err := sqldb.ContextHasManuscripts(original.Context)
	if err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if !hasManuscripts {
		if err := os.Remove(original.ContextFolder); err != nil {
			return errs.ErrOpPAInsertFailure
		}
	}

	if err := sqldb.DeleteOpPartInsertRename(oipr); err != nil {
		terminal.Debug("%v", err)
		return errs.ErrOpPAInsertFailure
	}

	return nil
}

// createFolderIfItDoesNotExist creates the destination folder
// and initializes or moves its part file.
func createFolderIfItDoesNotExist(mscp ctypes.Manuscript, originalPart int) error {
	if _, err := os.Stat(mscp.ContextFolder); !os.IsNotExist(err) {
		return nil
	}

	if err := files.CreateFolder(mscp.ContextFolder); err != nil {
		return err
	}

	if originalPart == 0 {
		return part.Write(ctypes.Part{
			Folder: mscp.ContextFolder,
			Part:   mscp.Part,
		})
	}

	originalFolder := filepath.Join(
		mscp.RootFolder,
		layout.Get(layout.FLDParted, originalPart),
	)

	return part.Rename(originalFolder, mscp.Part)
}

// createNewPart creates the new empty part and its metadata file.
func createNewPart(oip ctypes.OpInsertPart) error {
	if err := files.CreateFolder(oip.ContextFolder); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if err := part.Write(ctypes.Part{
		Folder: oip.ContextFolder,
		Part:   oip.Part,
	}); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	return nil
}
