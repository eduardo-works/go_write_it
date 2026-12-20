package legacy

import (
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

var (
	partContextPattern  = regexp.MustCompile(`^parte_(\d+)$`)
	partBaseNamePattern = regexp.MustCompile(`(?:^|_)p(\d+)(?:_|$)`)
	indexPattern        = regexp.MustCompile(`(?:^|_)i(\d+)(?:_|$)`)
	versionPattern      = regexp.MustCompile(`(?:^|_)v(\d+)(?:_|$)`)
	slugPattern         = regexp.MustCompile(`^(?:(?:p|i|v)\d+_)+(.+)$`)
)

// updateProject updates the historical creation date of the project.
func updateProject(date string) {
	if date == "" {
		return
	}

	if err := sqldb.UpdateProjectCreationDate(date); err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("Could not update project creation date.")
		return
	}

	terminal.Success("Project creation date updated: %s", date)
}

// updateFiles updates historical manuscript dates in the database.
func updateFiles(manuscripts []ctypes.Manuscript) {
	updated := 0
	failed := 0

	for _, mscp := range manuscripts {
		if err := sqldb.UpdateManuscriptDates(mscp); err != nil {
			terminal.Warning(
				"Could not update manuscript dates: %q",
				mscp.RelativePath,
			)

			failed++
			continue
		}

		updated++
	}

	if updated > 0 {
		terminal.Success("Manuscripts updated: %d", updated)
	}

	if failed > 0 {
		terminal.Warning("Manuscripts not updated: %d", failed)
	}
}

// parseFiles resolves legacy manuscript paths and assigns
// their historical dates to the registered manuscripts.
func parseFiles(toParse map[string]string) ([]ctypes.Manuscript, error) {
	p, err := resolver.Project()
	if err != nil {
		return nil, errs.ErrLegacy
	}

	manuscripts := make([]ctypes.Manuscript, 0, len(toParse))

	for relativePath, date := range toParse {
		mscp, err := resolveManuscript(p, relativePath)
		if err != nil {
			continue
		}

		mscp.CreatedAt = date

		manuscripts = append(manuscripts, *mscp)
	}

	if len(manuscripts) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// resolveManuscript resolves a legacy path to a registered manuscript.
func resolveManuscript(p *ctypes.Project, relativePath string) (*ctypes.Manuscript, error) {
	relativePath = strings.TrimSpace(relativePath)
	context := fetchContext(relativePath)
	baseName := filepath.Base(relativePath)

	mscp := ctypes.Manuscript{
		RelativePath: relativePath,
		BaseName:     baseName,
		Context:      context,
		Part:         fetchPart(context, baseName),
		Index:        fetchIndex(baseName),
		Version:      fetchVersion(baseName),
		Slug:         fetchSlug(baseName),
	}

	if err := resolver.ResolveLegacyManuscriptPaths(p, &mscp); err != nil {
		return nil, errs.ErrLegacy
	}

	found, err := sqldb.GetManuscriptFromRelativePath(mscp.RelativePath)
	if err != nil {
		return nil, errs.ErrLegacy
	}

	return &found, nil
}

// fetchContext extracts the context from a legacy manuscript path.
func fetchContext(path string) string {
	context := filepath.Base(filepath.Dir(path))

	if context == layout.Get(layout.FLDStandalone) ||
		context == layout.Get(layout.FLDChaptered) {
		return context
	}

	if partContextPattern.MatchString(context) {
		return context
	}

	return ""
}

// fetchPart extracts the part number from the context or base name.
func fetchPart(context, baseName string) int {
	part := fetchNumber(partContextPattern, context)
	if part != 0 {
		return part
	}

	return fetchNumber(partBaseNamePattern, baseName)
}

// fetchIndex extracts the manuscript index from the base name.
func fetchIndex(baseName string) int {
	return fetchNumber(indexPattern, baseName)
}

// fetchVersion extracts the manuscript version from the base name.
func fetchVersion(baseName string) int {
	return fetchNumber(versionPattern, baseName)
}

// fetchSlug extracts the manuscript slug from the base name.
func fetchSlug(baseName string) string {
	name := strings.TrimSuffix(baseName, filepath.Ext(baseName))

	matches := slugPattern.FindStringSubmatch(name)
	if len(matches) != 2 {
		return name
	}

	return matches[1]
}

// fetchNumber extracts a numeric value using the provided pattern.
func fetchNumber(pattern *regexp.Regexp, value string) int {
	matches := pattern.FindStringSubmatch(value)
	if len(matches) != 2 {
		return 0
	}

	number, err := strconv.Atoi(matches[1])
	if err != nil {
		return 0
	}

	return number
}
