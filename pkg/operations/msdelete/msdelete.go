package msdelete

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/parse"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Delete removes the last manuscript from its context.
func Delete(path string) error {
	if !preflight.CanDeleteManuscript() {
		return errs.ErrOpMsDeleteFailure
	}

	mscp, err := parse.Manuscript(path)
	if err != nil {
		return errs.ErrOpMsDeleteFailure
	}

	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpMsDeleteFailure
	}
	defer sqldb.Rollback()

	if !canDelete(*mscp) {
		return errs.ErrOpMsDeleteFailure
	}

	if err := sqldb.DeleteManuscript(*mscp); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to delete manuscript from database.")
		return errs.ErrOpMsDeleteFailure
	}

	if err := files.RemoveFile(mscp.FullPath); err != nil {
		return errs.ErrOpMsDeleteFailure
	}

	if err := sqldb.Commit(); err != nil {
		return errs.ErrOpMsDeleteFailure
	}

	snapshot.Freeze()

	return nil
}

// canDelete checks whether the manuscript is the last
// registered manuscript in its context.
func canDelete(m ctypes.Manuscript) bool {
	last, err := sqldb.GetHighestRevision(m.Context, 0)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve the last manuscript.")
		return false
	}

	if last.ID != m.ID {
		terminal.Warning("Only the last manuscript in the context can be deleted.")
		return false
	}

	return true
}
