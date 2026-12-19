package assemble

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files/master"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Assemble assembles the project and saves the master manuscript.
func Assemble() error {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("Could not locate project.")
		return errs.ErrOpPAssemble
	}

	asmb, err := assembleProject(p)
	if err != nil {
		return errs.ErrOpPAssemble
	}

	if err := master.WriteAssembled(p, *asmb); err != nil {
		return errs.ErrOpPAssemble
	}

	return nil
}

// assembleProject assembles the project using the applicable
// assembly method.
func assembleProject(p ctypes.Project) (*ctypes.Assemble, error) {
	asmb, err := assembleStandalone(p)
	if !errors.Is(err, errs.ErrNotApplicable) {
		return asmb, err
	}

	asmb, err = assembleChaptered(p)
	if !errors.Is(err, errs.ErrNotApplicable) {
		return asmb, err
	}

	asmb, err = assembleParted(p)
	if !errors.Is(err, errs.ErrNotApplicable) {
		return asmb, err
	}

	terminal.Error("Could not assemble project.")
	return nil, errs.ErrOpPAssemble
}
