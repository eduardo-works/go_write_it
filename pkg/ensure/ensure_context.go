package ensure

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
)

// ResourceFolder resolves and validates a project resource folder.
func ResourceFolder(value *string) error {
	return matchFolder(
		value,
		layout.MatchesResource,
		errs.ErrEnsureResourceFolder,
	)
}

// ContextFolder resolves and validates a project context folder.
func ContextFolder(value *string) error {
	return matchFolder(
		value,
		layout.MatchesContext,
		errs.ErrEnsureContextFolder,
	)
}

// ProjectFolder resolves and validates any known project subfolder.
func ProjectFolder(value *string) error {
	return matchFolder(
		value,
		layout.MatchesFolder,
		errs.ErrEnsureProjectFolder,
	)
}

// matchFolder resolves a folder, ensures its parent exists,
// and validates its name using the provided matcher.
func matchFolder(
	value *string,
	matches func(string) bool,
	matchErr error,
) error {
	folder, err := resolveFolder(value)
	if err != nil {
		return err
	}

	if err := ParentExists(&folder); err != nil {
		return err
	}

	if !matches(filepath.Base(folder)) {
		return matchErr
	}

	*value = folder

	return nil
}
