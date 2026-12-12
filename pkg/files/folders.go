package files

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// CreateFolder creates a single directory if it does not already exist.
// Its parent directory must exist.
func CreateFolder(folder string) error {
	if err := ensure.ParentExists(&folder); err != nil {
		return errs.ErrFolderCreate
	}

	if err := os.Mkdir(folder, 0755); err != nil {
		if errors.Is(err, os.ErrExist) {
			if err := ensure.IsFolder(&folder); err != nil {
				return errs.ErrFolderCreate
			}

			return nil
		}

		terminal.Warning("Could not create the folder %q: %v", folder, err)
		return errs.ErrFolderCreate
	}

	terminal.Info("Folder created %q", folder)

	return nil
}

// RemoveTree removes a directory and all its contents recursively.
func RemoveTree(folder string) error {
	if err := ensure.IsFolder(&folder); err != nil {
		return errs.ErrFolderDelete
	}

	if folder == filepath.Dir(folder) {
		terminal.Warning("Cannot remove the filesystem root.")
		return errs.ErrFolderDelete
	}

	if err := os.RemoveAll(folder); err != nil {
		terminal.Warning(
			"Failed to remove tree %q: %v",
			folder,
			err,
		)
		return errs.ErrFolderDelete
	}

	terminal.Info("Folder tree removed %q", folder)

	return nil
}
