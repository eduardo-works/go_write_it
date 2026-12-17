package normalizer

import (
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files/manuscript"
	"github.com/eduardo-works/go_writeit/pkg/files/part"
	"github.com/eduardo-works/go_writeit/pkg/finder"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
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

	normalizeParts(finder.FindParts(p))

	if err := normalizeManuscripts(finder.FindManuscripts(p)); err != nil && !errors.Is(err, errs.ErrNotApplicable) {
		return errs.ErrNormalizer
	}

	return nil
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
