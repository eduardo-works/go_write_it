package ensure

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// IsFile normalizes the path and ensures it is an existing regular file.
func IsFile(path *string) error {
	info, err := resolveFileInfo(path)
	if err != nil {
		return err
	}

	if !info.Mode().IsRegular() {
		terminal.Warning("Path is not a regular file: %q", *path)
		return errs.ErrEnsureFile
	}

	return nil
}

// IsMarkdown ensures the path has a Markdown file extension.
func IsMarkdown(path *string) error {
	if filepath.Ext(*path) != ".md" {
		terminal.Warning("Path is not a Markdown file: %q", *path)
		return errs.ErrEnsureMarkdown
	}

	return nil
}
