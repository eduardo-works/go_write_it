package paadd

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/scaffold"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Add appends a new part to the current project.
func Add() error {
	p, err := resolver.Project()
	if err != nil {
		return errs.ErrOpPAAdd
	}

	if !p.ProjectType.IsParted() {
		terminal.Warning("Project does not support parts.")
		return errs.ErrOpPAAdd
	}

	part := p.Parts + 1

	folder, err := p.Context(part)
	if err != nil {
		terminal.Debug("%v", err)
		return errs.ErrOpPAAdd
	}

	if err := sqldb.StartTransaction(); err != nil {
		return errs.ErrOpPAAdd
	}

	defer sqldb.Rollback()

	if err := sqldb.IncrementProjectParts(1); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to update project parts.")
		return errs.ErrOpPAAdd
	}

	if err := scaffold.AddPart(p, part); err != nil {
		return errs.ErrOpPAAdd
	}

	if err := sqldb.Commit(); err != nil {
		rollback(folder)
		return errs.ErrOpPAAdd
	}

	terminal.Success("Part %d created.", part)

	snapshot.Freeze()

	return nil
}

// rollback removes the newly created part folder.
func rollback(folder string) {
	if err := files.RemoveTree(folder); err != nil {
		terminal.Warning("Part rollback failed: %q", folder)
	}
}
