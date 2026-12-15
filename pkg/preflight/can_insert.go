package preflight

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanInsertManuscript checks whether a context has no pending
// insertion operation and the Git working tree is clean.
func CanInsertManuscript(context string) bool {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("Failed to retrieve project.")
		return false
	}

	items, err := sqldb.GetOpManuscriptInserts()
	if err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		terminal.Debug("%v", err)
		terminal.Error("Unable to check pending manuscript insert operations.")

		return false
	}

	for _, item := range items {
		if item.Context == context {
			terminal.Error("A manuscript insert operation is already pending in this context.")

			return false
		}
	}

	g, err := git.New(p)
	if err != nil {
		return false
	}

	return g.IsClean()
}
