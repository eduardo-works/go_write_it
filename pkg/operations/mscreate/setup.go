package mscreate

import (
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

func setup(path, title *string) error {
	if project == nil {
		found, err := resolver.Project()
		if err != nil {
			return errs.ErrOpMsCreateFailure
		}

		project = found
	}

	if project.ProjectType.IsStandalone() {
		*title = project.Title
	}

	if err := ensure.NotEmpty(title); err != nil {
		terminal.Error("A new manuscript needs a title.")
		return errs.ErrOpMsCreateFailure
	}

	if err := ensure.ContextFolder(path); err != nil {
		terminal.Error("A new manuscript needs to be created in a context folder.")
		return errs.ErrOpMsCreateFailure
	}

	project.Title = ensure.NormalizeTitle(*title)

	isChild, err := project.RootFolder.IsChild(*path)
	if err != nil {
		return errs.ErrOpMsCreateFailure
	}

	if !isChild {
		terminal.Error("The context folder does not belong to the project.")
		return errs.ErrOpMsCreateFailure
	}

	return nil
}
