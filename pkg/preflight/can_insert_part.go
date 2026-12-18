package preflight

import (
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CanInsertPart checks whether the project allows part insertion
// and whether the Git working tree is clean.
func CanInsertPart() bool {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not locate project.")
		return false
	}

	if !p.ProjectType.IsParted() {
		terminal.Warning("Only parted projects support part insertion.")
		return false
	}

	if p.Parts >= 99 {
		terminal.Warning("The project has reached the maximum number of parts.")
		return false
	}

	g, err := git.New(p)
	if err != nil {
		return false
	}

	if !g.IsRepository() {
		terminal.Warning("Project must be inside a Git repository.")
		return false
	}

	if !g.IsClean() {
		terminal.Warning("Git repository must be clean before inserting a part.")
		return false
	}

	return true
}
