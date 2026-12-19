package preflight

import (
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanDeleteManuscript checks whether the project environment
// allows manuscript deletion.
func CanDeleteManuscript() bool {
	g, err := git.New()
	if err != nil {
		return false
	}

	if !g.IsRepository() {
		terminal.Warning("Project must be inside a Git repository.")
		return false
	}

	if !g.IsClean() {
		terminal.Warning("Git repository must be clean before deleting a manuscript.")
		return false
	}

	return true
}
