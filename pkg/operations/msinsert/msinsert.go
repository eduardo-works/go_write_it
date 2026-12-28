package msinsert

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/parse"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Add registers a pending manuscript insertion operation.
//
// If first is true, the manuscript is inserted at the beginning
// of the context, regardless of the reference manuscript index.
func Add(path, title string, first bool) error {
	mscp, err := parse.Manuscript(path)
	if err != nil {
		return errs.ErrOpMsInsertFailure
	}

	if !preflight.CanInsertManuscript(mscp.Context) {
		return errs.ErrOpMsInsertFailure
	}

	if err := ensure.NotEmpty(&title); err != nil {
		terminal.Warning("Title cannot be empty.")
		return errs.ErrOpMsInsertFailure
	}

	title = ensure.NormalizeTitle(title)

	reference := *mscp

	if first {
		reference.Index = 0
	}

	pMscp := reference.PrepareToOpInsert(title)

	if err := resolver.ResolveManuscriptPaths(&pMscp); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to resolve manuscript paths.")
		return errs.ErrOpMsInsertFailure
	}

	iMscp := pMscp.ToOpInsert()
	iMscp.Reference = *mscp

	items, err := sqldb.GetManuscriptsAfterIndex(
		mscp.Context,
		reference.Index,
	)

	if err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		terminal.Debug("%v", err)
		terminal.Error("Failed to get manuscripts to rename.")
		return errs.ErrOpMsInsertFailure
	}

	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	defer sqldb.Rollback()

	if err := sqldb.AddOpManuscriptInsert(&iMscp); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to register manuscript insertion.")
		return errs.ErrOpMsInsertFailure
	}

	for _, item := range items {
		if err := sqldb.AddOpManuscriptInsertRename(iMscp, item); err != nil {
			terminal.Debug("%v", err)
			terminal.Error("Failed to register manuscript rename.")
			return errs.ErrOpMsInsertFailure
		}
	}

	if err := sqldb.Commit(); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	return nil
}

// Process processes pending manuscript insertion operations
// and returns the number of failed operations.
func Process() int {
	tiItems, err := sqldb.GetOpManuscriptInserts()
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return 0
		}

		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve pending manuscript insertions.")

		return 1
	}

	failures := 0

	for _, tiItem := range tiItems {
		if err := processTransaction(tiItem); err != nil {
			failures++
		}
	}

	if failures < len(tiItems) {
		snapshot.Freeze()
	}

	return failures
}

// processTransaction processes a manuscript insertion and its
// associated rename operations within a single database transaction.
func processTransaction(tiItem ctypes.OpInsertManuscript) error {
	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	defer sqldb.Rollback()

	trItems, err := sqldb.GetOpManuscriptInsertRenames(tiItem)
	if err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		terminal.Debug("%v", err)
		return errs.ErrOpMsInsertFailure
	}

	for _, trItem := range trItems {
		if err := processItemToRename(trItem); err != nil {
			return err
		}
	}

	if err := processItemToInsert(tiItem); err != nil {
		return err
	}

	if err := sqldb.Commit(); err != nil {
		return errs.ErrOpMsInsertFailure
	}

	return nil
}
