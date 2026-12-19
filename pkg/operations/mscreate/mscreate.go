package mscreate

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

var project *ctypes.Project

// Add registers a new manuscript creation operation.
func Add(path, title string) error {
	if !preflight.CanCreateManuscript() {
		return errs.ErrOpMsCreateFailure
	}

	if err := setup(&path, &title); err != nil {
		return err
	}

	mnsc, err := resolver.ResolveNewManuscript(path, title)
	if err != nil {
		return errs.ErrOpMsCreateFailure
	}

	if err := resolver.ResolveManuscriptPaths(&mnsc); err != nil {
		return errs.ErrOpMsCreateFailure
	}

	if err := ensure.ManuscriptCandidate(&mnsc); err != nil {
		return errs.ErrOpMsCreateFailure
	}

	if !preflight.IsManuscriptTitleAvailable(mnsc) {
		return errs.ErrOpMsCreateFailure
	}

	if err := sqldb.AddOpManuscriptCreate(mnsc); err != nil {
		terminal.Error(
			"Failed to add manuscript to create operation: %q",
			mnsc.RelativePath,
		)

		return errs.ErrOpMsCreateFailure
	}

	terminal.Info(
		"Manuscript added to create operation: %q",
		mnsc.RelativePath,
	)

	return nil
}

// Process processes all pending manuscript creation operations
// and returns the number of successfully processed operations.
func Process() int {
	items, err := sqldb.GetOpManuscriptsCreate()
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return 0
		}

		terminal.Error("Failed to fetch manuscripts to process: %v", err)

		return 0
	}

	processed := 0

	for _, item := range items {
		if err := processManuscript(item); err == nil {
			processed++
		}
	}

	if processed > 0 {
		snapshot.Freeze()
	}

	return processed
}
