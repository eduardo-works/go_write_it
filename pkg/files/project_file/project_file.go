package projectfile

import (
	"encoding/json"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

type projectFile struct {
	Project ctypes.Project `json:"project"`
	Files   []any          `json:"files"`
}

// Write generates and saves the project metadata file.
func Write(p ctypes.Project) error {
	data := projectFile{
		Project: p,
		Files:   []any{},
	}

	content, err := json.MarshalIndent(
		data,
		"",
		"    ",
	)
	if err != nil {
		terminal.Warning("Unable to encode project data: %s", err)
		return errs.ErrFileProject
	}

	path := filepath.Join(string(p.RootFolder), ctypes.ProjectFile)

	if err := files.OverwriteFile(path, string(content)+ctypes.LineBreak); err != nil {
		return errs.ErrFileProject
	}

	return nil
}
