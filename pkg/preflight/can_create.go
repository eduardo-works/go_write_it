package preflight

import (
	"errors"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanCreateProject reports whether the project can be safely created.
func CanCreateProject(project ctypes.Project) bool {
	if err := ensure.ParentExists((*string)(&project.RootFolder)); err != nil {
		return false
	}

	project.RootFolder = ctypes.RootFolder(
		filepath.Dir(string(project.RootFolder)),
	)

	g, err := git.NewFromProject(&project)
	if err != nil {
		return false
	}

	if !g.IsRepository() {
		terminal.Warning("Project must be created inside a Git repository.")
		return false
	}

	if !g.IsClean() {
		terminal.Warning("Git repository must be clean before creating a project.")
		return false
	}

	return true
}

// CanCreateManuscript reports whether a new manuscript
// creation operation can be registered.
func CanCreateManuscript() bool {
	items, err := sqldb.GetOpManuscriptsCreate()
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return true
		}

		terminal.Error("Failed to check pending manuscript creation operations: %v", err)

		return false
	}

	if len(items) > 0 {
		terminal.Warning("Process or cancel pending manuscript creation operations before adding a new manuscript.")

		return false
	}

	return true
}

// IsManuscriptTitleAvailable reports whether the manuscript slug
// is available among the latest versions of other manuscripts
// within the same context.
func IsManuscriptTitleAvailable(m ctypes.Manuscript) bool {
	exists, err := sqldb.ActiveManuscriptSlugExists(m)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Unable to validate manuscript title.")

		return false
	}

	if exists {
		terminal.Warning(
			"An active manuscript with the title %q already exists in this context.",
			m.Title,
		)

		return false
	}

	return true
}
