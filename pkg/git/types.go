package git

import (
	"os/exec"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Git manages Git operations for a writing project.
type Git struct {
	gitPath string
	project ctypes.Project
}

// New creates a Git instance and resolves the Git executable path.
func New(project ctypes.Project) (*Git, error) {
	path, err := exec.LookPath("git")
	if err != nil {
		terminal.Error("Unable to locate Git executable: %s", err)
		return nil, errs.ErrGit
	}

	return &Git{
		gitPath: path,
		project: project,
	}, nil
}
