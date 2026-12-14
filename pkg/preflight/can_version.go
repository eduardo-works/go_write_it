package preflight

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanVersionManuscript checks whether a manuscript
// has no pending version operation.
func CanVersionManuscript(m ctypes.Manuscript) bool {
	exists, err := sqldb.OpManuscriptVersionExists(m.ID)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Unable to check pending manuscript version operations.")

		return false
	}

	if exists {
		terminal.Warning(
			"A version operation is already pending for manuscript %q.",
			m.RelativePath,
		)

		return false
	}

	return true
}
