package ensure

import (
	"errors"
	"os"
	"path/filepath"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ResolveFolder expands the original path and returns its directory.
// A path with a file extension is assumed to point to a file.
// Neither the file nor the directory needs to exist.
func resolveFolder(path *string) (string, error) {
	if err := resolveExpandPath(path); err != nil {
		return "", err
	}

	if filepath.Ext(*path) != "" {
		return filepath.Dir(*path), nil
	}

	return *path, nil
}

// resolveFileInfo expands a path and retrieves its filesystem information.
// The entire path must exist.
func resolveFileInfo(path *string) (os.FileInfo, error) {
	if err := resolveExpandPath(path); err != nil {
		return nil, err
	}

	info, err := os.Stat(*path)
	if err != nil {
		if errors.Is(err, os.ErrNotExist) {
			terminal.Warning("Path does not exist: %q", *path)
			return nil, errs.ErrEnsureExists
		}

		terminal.Warning("Unable to access path %q: %v", *path, err)
		return nil, errs.ErrEnsureExpand
	}

	return info, nil
}

// resolveExpandPath expands the home directory prefix and converts
// the path into an absolute path. The path does not need to exist.
func resolveExpandPath(path *string) error {
	if err := NotEmpty(path); err != nil {
		terminal.Warning("Path cannot be empty.")
		return err
	}

	if err := resolveHome(path); err != nil {
		return err
	}

	abs, err := filepath.Abs(*path)
	if err != nil {
		terminal.Warning("Unable to expand path %q: %v", *path, err)
		return errs.ErrEnsureExpand
	}

	*path = abs

	return nil
}

// resolveHome expands the home directory prefix in the given path.
func resolveHome(path *string) error {
	if *path != "~" && !strings.HasPrefix(*path, "~/") {
		return nil
	}

	home, err := os.UserHomeDir()
	if err != nil {
		terminal.Warning("Unable to resolve home directory: %v", err)
		return errs.ErrEnsureExpand
	}

	*path = filepath.Join(home, strings.TrimPrefix(*path, "~"))

	return nil
}
