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

// ProcessManuscript processes a pending manuscript creation operation.
func ProcessManuscript(m ctypes.Manuscript) error {
	if err := ensure.ManuscriptCandidate(&m); err != nil {
		return errs.ErrOpNotProcessed
	}

	if err := manuscript.Write(m); err != nil {
		return errs.ErrOpNotProcessed
	}

	if err := sqldb.DeleteOpManuscriptCreate(m); err != nil {
		if info, statErr := os.Stat(m.FullPath); statErr == nil && info.Mode().IsRegular() {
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
		}

		return errs.ErrOpNotProcessed
	}

	return nil
}
