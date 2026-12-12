package ensure

import (
	"errors"
	"os"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Exists normalizes the path and ensures it exists.
func Exists(path *string) error {
	_, err := resolveFileInfo(path)
	return err
}

// NotExists normalizes the path and ensures it does not exist.
func NotExists(path *string) error {
	if err := resolveExpandPath(path); err != nil {
		return err
	}

	_, err := os.Lstat(*path)

	if errors.Is(err, os.ErrNotExist) {
		return nil
	}

	if err != nil {
		terminal.Warning("Unable to access path %q: %v", *path, err)
		return errs.ErrEnsureExpand
	}

	terminal.Warning("Path already exists: %q", *path)

	return errs.ErrEnsureNotExists
}

// IsFolder normalizes the path and ensures it is an existing directory.
func IsFolder(path *string) error {
	info, err := resolveFileInfo(path)
	if err != nil {
		return err
	}

	if !info.IsDir() {
		terminal.Warning("Path is not a directory: %q", *path)
		return errs.ErrEnsureFolder
	}

	return nil
}

// ParentExists normalizes the path and ensures its parent directory exists.
// The path itself does not need to exist.
func ParentExists(path *string) error {
	if err := resolveExpandPath(path); err != nil {
		return err
	}

	parent := filepath.Dir(*path)

	return IsFolder(&parent)
}
