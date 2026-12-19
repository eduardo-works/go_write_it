package resolver

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Project retrieves the current project from the database.
func Project() (*ctypes.Project, error) {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Could not locate project.")
		return nil, errs.ErrEnsureProject
	}

	return &p, nil
}
