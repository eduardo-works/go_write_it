package resolver

import (
	"path/filepath"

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
