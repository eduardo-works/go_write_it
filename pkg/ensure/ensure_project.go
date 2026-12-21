package ensure

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/naming"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ProjectCandidate normalizes and validates a candidate for project creation.
func ProjectCandidate(value *ctypes.Project) error {
	if err := projectBase(value); err != nil {
		return err
	}

	path := (*string)(&value.RootFolder)

	if err := resolveExpandPath(path); err != nil {
		return err
	}

	if err := projectCandidateFolderName(*path); err != nil {
		return err
	}

	if filepath.Base(*path) != value.Slug {
		*path = filepath.Join(*path, value.Slug)
	}

	if err := projectCandidateFolderName(*path); err != nil {
		return err
	}

	if err := ParentExists(path); err != nil {
		return err
	}

	if err := projectCandidateNotExists(*path); err != nil {
		return err
	}

	return nil
}

// projectCandidateFolderName rejects reserved project folder names.
func projectCandidateFolderName(path string) error {
	name := filepath.Base(path)

	if layout.MatchesFolder(name) {
		terminal.Warning("Reserved project folder name: %q.", name)
		return errs.ErrEnsureProjectCandidate
	}

	return nil
}

// Project normalizes and validates an existing project,
// including its root folder.
func Project(value *ctypes.Project) error {
	if err := projectBase(value); err != nil {
		return err
	}

	if err := value.RootFolder.Resolve(); err != nil {
		return err
	}

	return nil
}

// projectBase normalizes and validates the common project fields,
// excluding the ID and root folder.
func projectBase(value *ctypes.Project) error {
	value.Title = NormalizeTitle(value.Title)

	if err := NotEmpty(&value.Title); err != nil {
		terminal.Warning("The project title cannot be empty.")
		return err
	}

	value.Slug = naming.Slugify(value.Title)

	if err := NotEmpty(&value.Slug); err != nil {
		terminal.Warning("Unable to generate a slug from the project title.")
		return err
	}

	if err := PartsAndProjectType(&value.ProjectType, &value.Parts); err != nil {
		terminal.Warning("Invalid project type or number of parts.")
		return err
	}

	if err := NotEmpty(&value.Author); err != nil {
		terminal.Warning("The project author cannot be empty.")
		return err
	}

	if err := Email(&value.Email); err != nil {
		terminal.Warning("Invalid author email address: %q", value.Email)
		return err
	}

	if err := Phone(&value.Phone); err != nil {
		terminal.Warning("Invalid author phone number: %q", value.Phone)
		return err
	}

	if err := Date(&value.CreatedAt); err != nil {
		terminal.Warning("Invalid project creation date: %q", value.CreatedAt)
		return err
	}

	if err := Date(&value.UpdatedAt); err != nil {
		terminal.Warning("Invalid project update date: %q", value.UpdatedAt)
		return err
	}

	if value.UpdatedAt < value.CreatedAt {
		terminal.Warning("The update date cannot precede the creation date.")
		return errs.ErrEnsureDate
	}

	return nil
}

// projectCandidateNotExists ensures the candidate path does not exist.
func projectCandidateNotExists(path string) error {
	_, err := os.Lstat(path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		terminal.Warning("Unable to access path %q: %v", path, err)
		return errs.ErrEnsureExpand
	}

	terminal.Warning("Path already exists: %q.", path)

	return errs.ErrEnsureProjectCandidate
}
