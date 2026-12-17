package finder

import (
	"path/filepath"
	"regexp"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// partFilePattern matches both legacy and normalized part filenames.
var partFilePattern = regexp.MustCompile(
	`(?i)^(?:p\d+_)?(?:i0+_)?parte[-_ ]*\d+\.md$`,
)

// FindManuscripts returns all manuscript files found
// across the project's context folders.
func FindManuscripts(p ctypes.Project) []string {
	manuscripts := make([]string, 0)

	for _, file := range findProjectFiles(p) {
		if isPart(file) {
			continue
		}

		manuscripts = append(manuscripts, file)
	}

	return manuscripts
}

// FindParts returns all part files found across
// the project's context folders.
func FindParts(p ctypes.Project) []string {
	parts := make([]string, 0)

	for _, file := range findProjectFiles(p) {
		if !isPart(file) {
			continue
		}

		parts = append(parts, file)
	}

	return parts
}

// findProjectFiles returns all Markdown files found
// across the project's context folders.
func findProjectFiles(p ctypes.Project) []string {
	folders := fetchFolders(p)
	if len(folders) == 0 {
		terminal.Warning("The project has no context folders.")
		return nil
	}

	files := make([]string, 0)

	for _, folder := range folders {
		files = append(files, FindFiles(folder)...)
	}

	return files
}

// fetchFolders returns all context folders associated with
// the project according to its type and number of parts.
//
// Returns nil if any context folder cannot be resolved.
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

// isPart reports whether a file is located in a parted context
// and matches a recognized part filename pattern.
func isPart(file string) bool {
	folder := filepath.Base(filepath.Dir(file))
	baseName := filepath.Base(file)

	if !layout.MatchesParted(folder) {
		return false
	}

	return partFilePattern.MatchString(strings.TrimSpace(baseName))
}
