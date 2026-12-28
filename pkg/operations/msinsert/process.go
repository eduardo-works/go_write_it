package msinsert

import (
	"os"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// processItemToInsert creates and registers a new manuscript
// and removes its pending insertion operation.
func processItemToInsert(oim ctypes.OpInsertManuscript) error {
	m := oim.ToManuscript()

	if err := manuscript.Write(m); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	if err := handleManuscriptDB(m); err != nil {
		return err
	}

	if err := sqldb.DeleteOpManuscriptInsert(oim); err != nil {
		terminal.Debug("%v", err)
		terminal.Error(
			"Unable to delete insertion operation: %q",
			m.RelativePath,
		)

		return errs.ErrOpMsInsertFailure
	}

	return nil
}

// processItemToRename renumbers an existing manuscript,
// updates its database record, and removes its pending rename operation.
func processItemToRename(oimr ctypes.OpInsertManuscriptRename) error {
	original := oimr.Manuscript

	renamed, err := manuscript.InsertRename(original)
	if err != nil {
		return errs.ErrOpMsInsertFailure
	}

	if err := handleManuscriptDB(*renamed); err != nil {
		return err
	}

	if err := files.RemoveFile(original.FullPath); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	if err := sqldb.DeleteOpManuscriptInsertRename(oimr); err != nil {
		terminal.Debug("%v", err)
		terminal.Error(
			"Unable to delete rename operation: %q",
			original.RelativePath,
		)

		return errs.ErrOpMsInsertFailure
	}

	return nil
}

// handleManuscriptDB creates or updates a manuscript database record
// and removes the newly written file if the operation fails.
func handleManuscriptDB(m ctypes.Manuscript) error {
	var err error

	if m.ID != 0 {
		err = sqldb.UpdateManuscript(m)
	} else {
		err = sqldb.CreateManuscript(m)
	}

	if err == nil {
		return nil
	}

	terminal.Debug("%v", err)
	terminal.Error(
		"Unable to register manuscript: %q",
		m.RelativePath,
	)

	if err := os.Remove(m.FullPath); err != nil {
		terminal.Warning(
			"Unable to roll back manuscript operation: %q",
			m.FullPath,
		)
		terminal.Debug("%v", err)
	}

	return errs.ErrOpMsInsertFailure
}
