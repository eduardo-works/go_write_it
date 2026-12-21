package msversion

import (
	"errors"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/parse"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/snapshot"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Add registers a pending manuscript version operation.
func Add(path, title string) error {
	mscp, err := parse.Manuscript(path)
	if err != nil {
		return errs.ErrOpMsVersionFailure
	}

	latest, err := sqldb.GetLatestManuscript(mscp.Context, mscp.Index)
	if err != nil {
		terminal.Error("Unable to retrieve latest manuscript version.")
		return errs.ErrOpMsVersionFailure
	}

	if !preflight.CanVersionManuscript(latest) {
		return errs.ErrOpMsVersionFailure
	}

	newVersion := latest
	newVersion.ID = 0
	newVersion.Version++
	newVersion.CreatedAt = ""
	newVersion.UpdatedAt = ""

	title = strings.TrimSpace(title)
	if title != "" {
		newVersion.Title = ensure.NormalizeTitle(title)
	}

	if err := resolver.ResolveManuscriptPaths(&newVersion); err != nil {
		return errs.ErrOpMsVersionFailure
	}

	if err := ensure.ManuscriptCandidate(&newVersion); err != nil {
		return errs.ErrOpMsVersionFailure
	}

	if !preflight.IsManuscriptTitleAvailable(newVersion) {
		return errs.ErrOpMsVersionFailure
	}

	if err := sqldb.AddOpManuscriptVersion(latest.ID, title); err != nil {
		terminal.Debug("%v", err)
		terminal.Error("Unable to register manuscript version operation.")

		return errs.ErrOpMsVersionFailure
	}

	terminal.Info(
		"Manuscript version operation added: %q",
		newVersion.RelativePath,
	)

	return nil
}

func Process() int {
	items, err := sqldb.GetOpManuscriptsVersions()
	if err != nil {
		if errors.Is(err, errs.ErrNotApplicable) {
			return 0
		}

		terminal.Error("Failed to fetch manuscripts to process: %v", err)

		return 0
	}

	processed := 0

	for _, item := range items {
		if err := processManuscript(item); err == nil {
			processed++
		}
	}

	if processed > 0 {
		snapshot.Freeze()
	}

	return processed
}
