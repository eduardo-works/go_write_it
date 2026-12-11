package ensure

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// ProjectType normalizes and validates a project type.
func ProjectType(value *ctypes.ProjectType) error {
	value.Trim()

	if !value.IsValid() {
		*value = ctypes.PTStandalone
		return errs.ErrEnsureProjectType
	}

	return nil
}

// PartsAndProjectType normalizes and validates the relationship
// between the project type and the number of parts.
func PartsAndProjectType(projectType *ctypes.ProjectType, parts *int) error {
	if err := LessThan(parts, 100); err != nil {
		return err
	}

	if *parts > 0 {
		*projectType = ctypes.PTParted
		return nil
	}

	if err := ProjectType(projectType); err != nil {
		return err
	}

	if projectType.IsParted() {
		return errs.ErrEnsurePartsNotZero
	}

	return nil
}

// IndexAndProjectType ensures the index is compatible with the project type.
func IndexAndProjectType(projectType *ctypes.ProjectType, index *int) error {
	if err := ProjectType(projectType); err != nil {
		return err
	}

	if err := NotNegative(index); err != nil {
		return err
	}

	if projectType.IsStandalone() {
		if *index != 0 {
			return errs.ErrEnsureIndexZero
		}

		return nil
	}

	if *index == 0 {
		return errs.ErrEnsureIndexNotZero
	}

	return nil
}
