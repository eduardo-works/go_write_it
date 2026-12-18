package resolver

import (
	"fmt"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/layout"
)

// ParsePart returns the part number associated with the given folder.
//
// Returns zero if the folder is not a parted context.
func ParsePart(folder string) (int, error) {
	if err := ensure.ContextFolder(&folder); err != nil {
		return 0, err
	}

	name := filepath.Base(folder)

	for part := 1; part <= 99; part++ {
		if name == layout.Get(layout.FLDParted, part) {
			return part, nil
		}
	}

	return 0, nil
}

// ParseIndex extracts the manuscript index from its filename.
func ParseIndex(path string) (int, error) {
	return parseNumber(path, "i")
}

// ParseVersion extracts the manuscript version from its filename.
func ParseVersion(path string) (int, error) {
	return parseNumber(path, "v")
}

func parseNumber(path, prefix string) (int, error) {
	if err := ensure.IsFile(&path); err != nil {
		return 0, err
	}

	name := filepath.Base(path)
	name = strings.TrimSuffix(name, filepath.Ext(name))

	pattern := regexp.MustCompile("^" + prefix + `(\d+)$`)

	found := false
	number := 0

	for segment := range strings.SplitSeq(name, "_") {
		matches := pattern.FindStringSubmatch(segment)
		if matches == nil {
			continue
		}

		if found {
			return 0, fmt.Errorf(
				"duplicate %q segment in filename %q",
				prefix,
				name,
			)
		}

		value, err := strconv.Atoi(matches[1])
		if err != nil {
			return 0, err
		}

		number = value
		found = true
	}

	return number, nil
}

// parseRelativePath returns the project-relative path of a folder
// or manuscript, identifying files by their extension.
func ParseRelativePath(path string) string {
	path = strings.TrimRight(path, "/")
	parts := strings.Split(path, "/")
	last := parts[len(parts)-1]

	if strings.Contains(last, ".") && len(parts) > 1 {
		return strings.Join(parts[len(parts)-2:], "/")
	}

	return last
}
