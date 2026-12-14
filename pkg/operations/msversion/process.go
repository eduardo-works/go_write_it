package msversion

import (
	"os"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

func processManuscript(ovm ctypes.OpVerManuscript) error {
	mscp, err := sqldb.GetManuscript(ovm.ManuscriptID)
	if err != nil {
		terminal.Warning(
			"Unable to retrieve manuscript #%d from the database.",
			ovm.ManuscriptID,
		)

		return errs.ErrOpMsVersionFailure
	}

	created, err := manuscript.Version(mscp, ovm.Title)
	if err != nil {
		return errs.ErrOpMsVersionFailure
	}

	if err := sqldb.CreateManuscript(created); err != nil {
		terminal.Debug("%v", err)
		terminal.Error(
			"Unable to register manuscript version: %q.",
			created.RelativePath,
		)

		if err := os.Remove(created.FullPath); err != nil {
			terminal.Warning(
				"Rollback failed. Please remove the file manually: %q.",
				created.FullPath,
			)
		}

		return errs.ErrOpMsVersionFailure
	}

	if err := sqldb.DeleteOpManuscriptVersion(ovm); err != nil {
		terminal.Debug("%v", err)
		terminal.Warning(
			"Manuscript version created, but operation #%d could not be removed.",
			ovm.OpID,
		)

		terminal.Warning(
			"Please remove the pending operation manually: DELETE FROM op_manuscripts_version WHERE id = %d;",
			ovm.OpID,
		)
	}

	return nil
}
