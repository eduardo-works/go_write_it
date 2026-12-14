package mscreate

import (
	"fmt"
	"os"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// processManuscript processes a pending manuscript creation operation.
func processManuscript(m ctypes.Manuscript) error {
	if err := ensure.ManuscriptCandidate(&m); err != nil {
		return errs.ErrOpNotProcessed
	}

	if err := manuscript.Write(m); err != nil {
		return errs.ErrOpNotProcessed
	}

	if err := sqldb.CreateManuscript(m); err != nil {
		terminal.Debug("%v", err)
		terminal.Error(
			"Unable to register manuscript: %q",
			m.RelativePath,
		)

		if err := os.Remove(m.FullPath); err != nil {
			terminal.Warning(
				"Unable to roll back manuscript creation: %q",
				m.FullPath,
			)
			terminal.Debug("%v", err)
		}

		return errs.ErrOpNotProcessed
	}

	if err := sqldb.DeleteOpManuscriptCreate(m); err != nil {
		terminal.Warning(
			"The manuscript was created, but the pending operation could not be removed.",
		)

		terminal.Warning(
			"Please remove the pending operation manually using the following SQL:",
		)

		terminal.Line(fmt.Sprintf(
			"DELETE FROM op_manuscripts_create WHERE relative_path = '%s';",
			strings.ReplaceAll(m.RelativePath, "'", "''"),
		))

		return errs.ErrOpNotProcessed
	}

	return nil
}
