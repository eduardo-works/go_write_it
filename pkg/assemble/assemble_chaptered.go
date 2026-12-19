package assemble

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// assembleChaptered assembles the latest version of each
// manuscript in a chaptered project.
func assembleChaptered(p ctypes.Project) (*ctypes.Assemble, error) {
	if !p.ProjectType.IsChaptered() {
		return nil, errs.ErrNotApplicable
	}

	context, err := p.Context(0)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve context.")
		return nil, errs.ErrOpPAssemble
	}

	asmb := ctypes.Assemble{}

	if err := assembleContext(p, &asmb, context); err != nil {
		return nil, err
	}

	return &asmb, nil
}
