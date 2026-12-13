package ensure

import (
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/naming"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Manuscript validates and normalizes an existing manuscript.
func Manuscript(value *ctypes.Manuscript) error {
	if err := manuscriptComplete(value); err != nil {
		return err
	}

	return IsFile(&value.FullPath)
}

// ManuscriptCandidate validates and normalizes a manuscript
// that has not yet been created.
func ManuscriptCandidate(value *ctypes.Manuscript) error {
	if err := manuscriptComplete(value); err != nil {
		return err
	}

	_, err := os.Lstat(value.FullPath)

	if err == nil {
		terminal.Warning(
			"Manuscript path already exists: %q",
			value.FullPath,
		)

		return errs.ErrEnsureNotExist
	}

	if !os.IsNotExist(err) {
		return err
	}

	return nil
}

// ManuscriptBase validates and normalizes the manuscript fields
// required to resolve its reference and file paths.
func ManuscriptBase(value *ctypes.Manuscript) error {
	if err := NotEmpty((*string)(&value.RootFolder)); err != nil {
		return err
	}

	if err := ContextFolder(&value.ContextFolder); err != nil {
		return err
	}

	isChild, err := ctypes.RootFolder(value.RootFolder).IsChild(value.ContextFolder)
	if err != nil {
		return err
	}

	if !isChild {
		terminal.Warning(
			"Context folder is outside the project: %q",
			value.ContextFolder,
		)

		return errs.ErrEnsureProjectFolder
	}

	value.Context = filepath.Base(value.ContextFolder)

	if err := NotEmpty(&value.Context); err != nil {
		return err
	}

	if err := ProjectType(&value.ProjectType); err != nil {
		return err
	}

	if err := PartsAndProjectType(&value.ProjectType, &value.Part); err != nil {
		return err
	}

	if err := NotEmpty(&value.Title); err != nil {
		return err
	}

	value.Slug = naming.Slugify(value.Title)

	if err := NotEmpty(&value.Slug); err != nil {
		return err
	}

	return nil
}

// manuscriptComplete validates and normalizes all manuscript fields,
// including its resolved reference, file paths and dates.
func manuscriptComplete(value *ctypes.Manuscript) error {
	if err := ManuscriptBase(value); err != nil {
		return err
	}

	if err := IndexAndProjectType(&value.ProjectType, &value.Index); err != nil {
		return err
	}

	if err := NotNegative(&value.Version); err != nil {
		return err
	}

	if err := LessThan(&value.Version, 99); err != nil {
		return err
	}

	if err := ParentExists(&value.FullPath); err != nil {
		return err
	}

	if err := IsMarkdown(&value.FullPath); err != nil {
		return err
	}

	isChild, err := ctypes.RootFolder(value.RootFolder).IsChild(value.FullPath)
	if err != nil {
		return err
	}

	if !isChild {
		terminal.Warning(
			"Manuscript file is outside the project: %q",
			value.FullPath,
		)

		return errs.ErrEnsureProjectFolder
	}

	if filepath.Dir(value.FullPath) != value.ContextFolder {
		terminal.Warning(
			"Manuscript file is outside its context folder: %q",
			value.FullPath,
		)

		return errs.ErrEnsureProjectFolder
	}

	value.BaseName = filepath.Base(value.FullPath)

	relativePath, err := filepath.Rel(
		string(value.RootFolder),
		value.FullPath,
	)
	if err != nil {
		return err
	}

	value.RelativePath = relativePath

	if err := Date((*string)(&value.CreatedAt)); err != nil {
		return err
	}

	if err := Date((*string)(&value.UpdatedAt)); err != nil {
		return err
	}

	if value.UpdatedAt < value.CreatedAt {
		terminal.Warning("The update date cannot precede the creation date.")
		return errs.ErrEnsureDate
	}

	return nil
}
