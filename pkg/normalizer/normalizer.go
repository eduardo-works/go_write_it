package normalizer

import (
	"errors"
	"path/filepath"
	"regexp"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/files/part"
	"github.com/eduardo-works/go_writeit/pkg/finder"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// partFilePattern matches both legacy and normalized part filenames.
var partFilePattern = regexp.MustCompile(
	`(?i)^(?:p\d+_)?(?:i0+_)?parte[-_ ]*\d+\.md$`,
)

// Normalize normalizes part and manuscript filenames
// across all project context folders.
//
// Part normalization failures are non-critical and do not
// interrupt the operation. Manuscript normalization failures
// terminate the operation immediately.
func Normalize(p ctypes.Project) error {
	if !preflight.CanNormalize(p) {
		return errs.ErrNormalizer
	}

	folders := fetchFolders(p)
	if len(folders) == 0 {
		terminal.Error("The project has no context folders.")
		return errs.ErrNormalizer
	}

	parts := make([]string, 0)
	manuscripts := make([]string, 0)

	for _, folder := range folders {
		found := finder.FindFiles(folder)
		if len(found) == 0 {
			terminal.Warning("No files found in %q", folder)
			continue
		}

		for _, item := range found {
			if fetchParts(item, &parts) {
				continue
			}

			fetchManuscripts(item, &manuscripts)
		}
	}

	normalizeParts(parts)

	if err := normalizeManuscripts(manuscripts); err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		return errs.ErrNormalizer
	}

	return nil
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

// fetchManuscripts appends a file to the manuscript collection
// if it is not recognized as a part file.
func fetchManuscripts(file string, manuscripts *[]string) {
	if isPart(file) {
		return
	}

	*manuscripts = append(*manuscripts, file)
}

// normalizeManuscripts normalizes all collected manuscript files.
//
// Returns ErrNotApplicable if no manuscripts are available.
// Stops immediately if any manuscript cannot be normalized.
func normalizeManuscripts(manuscripts []string) error {
	if len(manuscripts) == 0 {
		return errs.ErrNotApplicable
	}

	for _, path := range manuscripts {
		if err := manuscript.Normalize(path); err != nil {
			terminal.Error("Failed to normalize %q", path)
			return errs.ErrNormalizer
		}
	}

	return nil
}

// fetchParts appends a file to the part collection if it
// matches a recognized part filename.
//
// Returns true if the file was added to the collection.
func fetchParts(file string, parts *[]string) bool {
	if !isPart(file) {
		return false
	}

	*parts = append(*parts, file)

	return true
}

// normalizeParts normalizes all collected part files.
//
// Failures are reported as warnings and do not interrupt
// the normalization process.
func normalizeParts(parts []string) {
	if len(parts) == 0 {
		return
	}

	for _, path := range parts {
		if err := part.Normalize(path); err != nil {
			terminal.Warning("Failed to normalize %q", path)
			continue
		}
	}
}
