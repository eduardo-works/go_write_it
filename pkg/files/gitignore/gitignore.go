package gitignore

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/files"
)

// FileName defines the Git ignore filename.
const FileName = ".gitignore"

// content defines the default Git ignore rules for Writeit projects.
const content = `# Ignore all files by default
*

# Allow directory traversal
!*/

# Git configuration
!.gitignore
!.gitkeep

# Manuscripts and project resources
!*.md
!*.txt
!*.json
!*.yaml
!*.yml

# Writeit project metadata
!.writeit

# Writeit internal files
.writeit_data
.writeit_data-*
.writeit.log
.writeit.log.*

# Temporary files and backups
*.tmp
*.temp
*.bak
*.swp
*.swo
*~
.~lock.*

# Temporary directories
.cache/
.tmp/
temp/
tmp/
`

// Write creates the default Git ignore file in the specified directory.
// Existing files are preserved.
// Failures do not interrupt the calling operation.
func Write(folder string) {
	if err := ensure.IsFolder(&folder); err != nil {
		return
	}

	path := filepath.Join(folder, FileName)

	files.WriteFileUnimportant(path, content)
}
