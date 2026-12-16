package pimport

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Process imports manuscripts from the project context folders.
func Process() int {
	p, err := sqldb.GetProject()
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Failed to retrieve project.")
		return 0
	}

	folders := fetchFolders(p)
	if len(folders) == 0 {
		return 0
	}

	// Process context folders.

	return 0
}

func fetchFiles(files *[]ctypes.Manuscript, p ctypes.Project, folder string) error {
	return nil
}

func fetchFolders(p ctypes.Project) []string {
	folders := make([]string, 0)

	if !p.ProjectType.IsParted() {
		context, err := p.Context(0)
		if err != nil {
			terminal.Error("Failed to retrieve context.")
			return nil
		}

		return append(folders, context)
	}

	for part := range p.Parts {
		context, err := p.Context(part + 1)
		if err != nil {
			terminal.Error("Failed to retrieve context.")
			return nil
		}

		folders = append(folders, context)
	}

	return folders
}
