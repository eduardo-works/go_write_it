package painsert

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// handleInsert registers a part insertion operation, with or without
// splitting the reference part.
//
// All manuscript transfers and subsequent part renames are registered
// within a single database transaction.
//
// Returns ErrOpPAInsertFailure if the operation cannot be registered.
func handleInsert(opip ctypes.OpPartInsertParse) error {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve project.")
		return errs.ErrOpPAInsertFailure
	}

	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpPAInsertFailure
	}
	defer sqldb.Rollback()

	oip, err := addToDB(opip)
	if err != nil {
		return err
	}

	if err := handleSubsequentParts(p, oip); err != nil {
		return err
	}

	if err := handleSplitPart(oip); err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		return err
	}

	if err := sqldb.Commit(); err != nil {
		return errs.ErrOpPAInsertFailure
	}

	return nil
}

// addToDB registers a part insertion operation and associates the
// reference manuscript when the operation involves a part split.
//
// Returns the registered operation with its generated database ID,
// or ErrOpPAInsertFailure if registration fails.
func addToDB(opip ctypes.OpPartInsertParse) (ctypes.OpInsertPart, error) {
	oip := opip.ToOpInsertPart()

	if !opip.IsFolder {
		relative := resolver.ParseRelativePath(opip.OriginalPath)

		mscp, err := sqldb.GetManuscriptFromRelativePath(relative)
		if err != nil {
			terminal.Error("Failed to retrieve manuscript %q: %v", relative, err)
			return ctypes.OpInsertPart{}, errs.ErrOpPAInsertFailure
		}

		oip.ManuscriptID = mscp.ID
		oip.Manuscript = mscp
	}

	if err := sqldb.AddOpPartInsert(&oip); err != nil {
		terminal.Error("Failed to register part insertion: %v", err)
		return ctypes.OpInsertPart{}, errs.ErrOpPAInsertFailure
	}

	return oip, nil
}

// handleSubsequentParts registers manuscript renames for all parts
// following the reference part, in descending order.
//
// Empty parts are skipped, as they contain no manuscripts to rename.
func handleSubsequentParts(p ctypes.Project, oip ctypes.OpInsertPart) error {
	firstPart := oip.ReferencePart() + 1

	for part := p.Parts; part >= firstPart; part-- {
		context := layout.Get(layout.FLDParted, part)

		manuscripts, err := sqldb.GetManuscriptsByContext(context)
		if errors.Is(err, errs.ErrNotApplicable) {
			continue
		}

		if err != nil {
			terminal.Debug("%v", err)
			terminal.Error("Failed to retrieve manuscripts from %q.", context)
			return errs.ErrOpPAInsertFailure
		}

		for _, mscp := range manuscripts {
			if err := handleSubsequentManuscriptPart(oip, mscp); err != nil {
				return err
			}
		}
	}

	return nil
}

// handleSubsequentManuscriptPart registers a manuscript rename,
// preserving its index and shifting its part according to the
// insertion operation.
func handleSubsequentManuscriptPart(oip ctypes.OpInsertPart, m ctypes.Manuscript) error {
	offset := 1
	if oip.IsSplit() {
		offset = 2
	}

	oipr := ctypes.OpInsertPartRename{
		OperationID:  oip.ID,
		Operation:    oip,
		ManuscriptID: m.ID,
		Manuscript:   m,
		Part:         m.Part + offset,
		Index:        m.Index,
	}

	if err := sqldb.AddOpPartInsertRename(oipr); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to register manuscript rename: %q.", m.RelativePath)
		return errs.ErrOpPAInsertFailure
	}

	return nil
}

// handleSplitPart registers the transfer of manuscripts following
// the reference manuscript to the part after the newly inserted one.
//
// Manuscripts are reindexed starting at 10, in increments of 10,
// preserving the original order and all versions of each manuscript.
//
// Returns ErrNotApplicable if the operation does not involve a split,
// or ErrOpPAInsertFailure if the transfers cannot be registered.
func handleSplitPart(oip ctypes.OpInsertPart) error {
	if !oip.IsSplit() {
		return errs.ErrNotApplicable
	}

	manuscripts, err := sqldb.GetManuscriptsWithIndexHigher(oip)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve manuscripts to transfer.")
		return errs.ErrOpPAInsertFailure
	}

	newPart := oip.Part + 1
	newIndex := 0
	previousIndex := 0

	for _, mscp := range manuscripts {
		if mscp.Index != previousIndex {
			newIndex += 10
			previousIndex = mscp.Index
		}

		oipr := ctypes.OpInsertPartRename{
			OperationID:  oip.ID,
			Operation:    oip,
			ManuscriptID: mscp.ID,
			Manuscript:   mscp,
			Part:         newPart,
			Index:        newIndex,
		}

		if err := sqldb.AddOpPartInsertRename(oipr); err != nil {
			terminal.Debug("%v", err)
			terminal.Error("Failed to register manuscript transfer: %q.", mscp.RelativePath)
			return errs.ErrOpPAInsertFailure
		}
	}

	return nil
}
