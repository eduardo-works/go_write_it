package gitkeep

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/files"
)

// FileName defines the Git placeholder filename.
const FileName = ".gitkeep"

// Write creates a Git placeholder file in a known project folder.
// Failures do not interrupt the calling operation.
func Write(folder string) {
	if err := ensure.ProjectFolder(&folder); err != nil {
		return
	}

	path := filepath.Join(folder, FileName)

	files.WriteFileUnimportant(path, "")
}
