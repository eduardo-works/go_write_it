package preflight

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/git"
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

	g, err := git.New(project)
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
