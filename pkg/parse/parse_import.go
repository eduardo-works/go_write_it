package parse

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/resolver"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// ManuscriptImport reconstructs an unregistered manuscript
// from its file path, content and project context.
func ManuscriptImport(path *string) (*ctypes.Manuscript, error) {
	proj, err := sqldb.GetProject()
	if err != nil {
		terminal.Error("Could not locate project.")
		return nil, errs.ErrParse
	}

	isChild, err := proj.RootFolder.IsChild(*path)
	if err != nil || !isChild {
		return nil, errs.ErrParse
	}

	contextFolder := filepath.Dir(*path)
	if err := ensure.ContextFolder(&contextFolder); err != nil {
		return nil, errs.ErrParse
	}

	part, err := resolver.ParsePart(contextFolder)
	if err != nil {
		return nil, errs.ErrParse
	}

	index, err := resolver.ParseIndex(*path)
	if err != nil {
		return nil, errs.ErrParse
	}

	version, err := resolver.ParseVersion(*path)
	if err != nil {
		return nil, errs.ErrParse
	}

	title, err := files.ReadTitle(*path)
	if err != nil {
		return nil, errs.ErrParse
	}

	today := ensure.Today()

	mscp := ctypes.Manuscript{
		RootFolder:    string(proj.RootFolder),
		ContextFolder: contextFolder,
		Title:         title,
		ProjectType:   proj.ProjectType,
		Part:          part,
		Index:         index,
		Version:       version,
		CreatedAt:     today,
		UpdatedAt:     today,
	}

	if err := resolver.ResolveManuscriptPaths(&mscp); err != nil {
		return nil, errs.ErrParse
	}

	return &mscp, nil
}
