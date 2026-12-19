package assemble

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// assembleParted assembles all parts and their latest manuscripts.
func assembleParted(p ctypes.Project) (*ctypes.Assemble, error) {
	if !p.ProjectType.IsParted() {
		return nil, errs.ErrNotApplicable
	}

	asmb := ctypes.Assemble{}

	for part := range p.Parts {
		context, err := p.Context(part + 1)
		if err != nil {
			terminal.Debug("%v", err)
			terminal.Error("Failed to retrieve context.")
			return nil, errs.ErrOpPAssemble
		}

		if err := readPart(
			&asmb,
			context,
			part+1,
		); err != nil {
			return nil, err
		}

		if err := assembleContext(p, &asmb, context); err != nil {
			return nil, err
		}
	}

	return &asmb, nil
}
