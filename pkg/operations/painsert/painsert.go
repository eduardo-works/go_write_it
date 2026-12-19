package painsert

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Add validates and registers a part insertion operation.
//
// If the path points to a part folder, a new empty part is inserted
// immediately after the selected part.
//
// If the path points to a registered manuscript, the selected part
// is split after the manuscript's index, inserting an empty part
// between the two resulting parts.
//
// Returns ErrOpPAInsertFailure if validation or registration fails.
func Add(path string) error {
	if !preflight.CanInsertPart() {
		return errs.ErrOpPAInsertFailure
	}

	opip, err := prepareParse(path)
	if err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if err := confirmNotLastIndex(opip); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	return handleInsert(opip)
}

// Process processes all pending part insertion operations
// and returns the number of failed operations.
func Process() int {
	oips, err := sqldb.GetOpPartInserts()
	if errors.Is(err, errs.ErrNotApplicable) {
		return 0
	}

	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve pending part insertions.")
		return 1
	}

	failures := 0

	project, err := resolver.Project()
	if err != nil {
		return 0
	}

	for _, oip := range oips {
		if err := processOperation(*project, oip); err != nil {
			failures++
		}
	}

	return failures
}

// processOperation processes an individual part insertion
// operation within a single database transaction.
func processOperation(p ctypes.Project, oip ctypes.OpInsertPart) error {
	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpPAInsertFailure
	}
	defer sqldb.Rollback()

	oiprs, err := sqldb.GetOpPartInsertRenames(oip)
	if err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve renames for part %d.", oip.Part)
		return errs.ErrOpPAInsertFailure
	}

	for _, oipr := range oiprs {
		if err := processRename(oipr); err != nil {
			return err
		}
	}

	if err := createNewPart(oip); err != nil {
		return err
	}

	if err := sqldb.DeleteOpPartInsert(oip); err != nil {
		terminal.Debug("%v", err)
		return errs.ErrOpPAInsertFailure
	}

	if err := sqldb.IncrementProjectParts(1); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	if err := sqldb.Commit(); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	snapshot.Freeze()

	return nil
}
