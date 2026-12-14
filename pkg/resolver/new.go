package resolver

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ResolveNewManuscript resolves the properties of a new manuscript.
//
// A new manuscript always starts at version 1.
// Standalone projects cannot contain more than one manuscript.
func ResolveNewManuscript(folder string, title string) (ctypes.Manuscript, error) {
	if err := ensure.ContextFolder(&folder); err != nil {
		return ctypes.Manuscript{}, err
	}

	part, err := ParsePart(folder)
	if err != nil {
		terminal.Error("Failed to parse part.")
		return ctypes.Manuscript{}, err
	}

	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("Failed to retrieve project.")
		return ctypes.Manuscript{}, err
	}

	manuscript, err := p.PrefillManuscript(part, title)
	if err != nil {
		terminal.Error("Failed to prefill manuscript.")
		return ctypes.Manuscript{}, err
	}

	found, err := sqldb.GetHighestRevision(manuscript.Context, 0)
	if err != nil && !errors.Is(err, errs.ErrManuscriptNotFound) {
		terminal.Error("Failed to retrieve the highest manuscript revision.")
		return ctypes.Manuscript{}, err
	}

	if p.ProjectType.IsStandalone() && err == nil {
		terminal.Error("A standalone manuscript already exists.")
		return ctypes.Manuscript{}, errs.ErrManuscriptAlreadyExists
	}

	manuscript.Index = 0
	manuscript.Version = 1
	manuscript.CreatedAt = ensure.Today()
	manuscript.UpdatedAt = ensure.Today()

	if !p.ProjectType.IsStandalone() {
		manuscript.Index = found.Index + 10
	}

	return manuscript, nil
}
