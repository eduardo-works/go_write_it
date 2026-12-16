package preflight

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanNormalize checks whether the project meets the requirements
// for filename normalization.
func CanNormalize(p ctypes.Project) bool {
	g, err := git.New(p)
	if err != nil {
		return false
	}

	if !g.IsRepository() {
		terminal.Warning("Project must be inside a Git repository.")
		return false
	}

	if !g.IsClean() {
		terminal.Warning("Git repository must be clean before normalizing files.")
		return false
	}

	manuscripts, err := sqldb.GetManuscripts()
	if err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve manuscripts.")
		return false
	}

	if len(manuscripts) > 0 {
		terminal.Warning(
			"Cannot normalize files while manuscripts are registered in the database.",
		)
		return false
	}

	return true
}
