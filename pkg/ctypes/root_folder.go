package ctypes

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Trim removes leading and trailing whitespace.
func (r *RootFolder) Trim() {
	*r = RootFolder(strings.TrimSpace(string(*r)))
}

// IsChild reports whether the given path is a descendant of the root folder.
func (r RootFolder) IsChild(path string) (bool, error) {
	relative, err := filepath.Rel(string(r), path)
	if err != nil {
		terminal.Debug("Is Child error: %v", err)
		return false, errs.ErrNotChild
	}

	return relative != "." &&
		relative != ".." &&
		!strings.HasPrefix(relative, ".."+string(filepath.Separator)), nil
}

// Resolve locates the project root folder by searching its ancestors.
func (r *RootFolder) Resolve() error {
	r.Trim()

	if *r == "" {
		terminal.Warning("Path cannot be empty.")
		return errs.ErrEnsureNotEmpty
	}

	path, err := filepath.Abs(string(*r))
	if err != nil {
		terminal.Warning("Unable to resolve path %q: %v", *r, err)
		return errs.ErrEnsureExpand
	}

	info, err := os.Stat(path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			terminal.Warning("Path does not exist: %q", path)
			return errs.ErrEnsureExpand
		}

		terminal.Warning("Unable to access path %q: %v", path, err)
		return errs.ErrEnsureExpand
	}

	if !info.IsDir() {
		path = filepath.Dir(path)
	}

	return r.findProjectRoot(path)
}

// Relative returns the path relative to the project root folder.
// It fails if the given path is outside the project root.
func (r *RootFolder) Relative(path string) (string, error) {
	child, err := r.IsChild(path)
	if err != nil {
		return "", err
	}

	if !child {
		terminal.Warning("Path is outside the project root: %q", path)
		return "", errs.ErrNotChild
	}

	return filepath.Rel(string(*r), path)
}

func (r *RootFolder) findProjectRoot(path string) error {
	for {
		marker := filepath.Join(path, ProjectFile)
		info, err := os.Stat(marker)

		if err == nil && info.Mode().IsRegular() {
			*r = RootFolder(path)
			return nil
		}

		if err != nil && !errors.Is(err, os.ErrNotExist) {
			terminal.Warning("Unable to access project file %q: %v", marker, err)
			return errs.ErrEnsureExpand
		}

		parent := filepath.Dir(path)

		if parent == path {
			break
		}

		path = parent
	}

	terminal.Warning("No project root folder found.")
	return errs.ErrEnsureExpand
}
