package scaffold

import (
	"errors"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/files"
	"github.com/eduardo-works/go_writeit/pkg/files/gitignore"
	"github.com/eduardo-works/go_writeit/pkg/files/gitkeep"
	"github.com/eduardo-works/go_writeit/pkg/files/master"
	"github.com/eduardo-works/go_writeit/pkg/files/part"
	projectfile "github.com/eduardo-works/go_writeit/pkg/files/project_file"
	"github.com/eduardo-works/go_writeit/pkg/git"
	"github.com/eduardo-works/go_writeit/pkg/layout"
	"github.com/eduardo-works/go_writeit/pkg/preflight"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// Scaffold validates the project and creates its initial directory
// structure, metadata files, resource folders and context folders.
//
// If project creation fails, the entire project directory is removed.
// Operations that are not applicable to the project type are skipped.
// Git failures are reported without rolling back the created project.
func Scaffold(p *ctypes.Project) (err error) {
	if err := ensure.ProjectCandidate(p); err != nil {
		return errs.ErrScaffold
	}

	if !preflight.CanCreateProject(*p) {
		return errs.ErrScaffold
	}

	g, err := git.NewFromProject(p)
	if err != nil {
		return errs.ErrScaffold
	}

	folder := string(p.RootFolder)

	if err := files.CreateFolder(folder); err != nil {
		return errs.ErrScaffold
	}

	defer rollback(p, &err)

	if err := createRootFiles(*p); err != nil {
		return err
	}

	if err := createResourceFolders(*p); err != nil {
		return err
	}

	if err := createSingleContextFolder(*p); err != nil &&
		!errors.Is(err, errs.ErrNotApplicable) {
		return err
	}

	if err := createPartedContextFolders(p); err != nil &&
		!errors.Is(err, errs.ErrNotApplicable) {
		return err
	}

	if err := sqldb.Create(folder); err != nil {
		return errs.ErrScaffold
	}

	if err := sqldb.CreateProject(*p); err != nil {
		return errs.ErrScaffold
	}

	if err := g.Add(); err != nil {
		terminal.Warning("Project created, but Git staging failed.")
		return nil
	}

	if err := g.Commit(); err != nil {
		terminal.Warning("Project created, but Git commit failed.")
	}

	return nil
}

// AddPart creates the directory and default Markdown file
// for the specified project part.
//
// This function can also be used independently of the initial
// scaffolding process to add parts to an existing project.
//
// It does not update project metadata, the database, or the
// number of parts.
// It returns ErrNotApplicable if the project is not parted.
func AddPart(p *ctypes.Project, pa int) error {
	if !p.ProjectType.IsParted() {
		return errs.ErrNotApplicable
	}

	if err := ensure.IsFolder((*string)(&p.RootFolder)); err != nil {
		return errs.ErrScaffold
	}

	folder, err := p.Context(pa)
	if err != nil {
		return errs.ErrScaffold
	}

	if err := files.CreateFolder(folder); err != nil {
		return errs.ErrScaffold
	}

	prt := part.NewDefault(string(p.RootFolder), pa)

	if err := part.Write(prt); err != nil {
		return errs.ErrScaffold
	}

	return nil
}

// createRootFiles creates the project metadata file, the initial
// master document and the Git ignore file.
func createRootFiles(p ctypes.Project) error {
	if err := projectfile.Write(p); err != nil {
		return errs.ErrScaffold
	}

	if err := master.Write(p); err != nil {
		return errs.ErrScaffold
	}

	gitignore.Write(string(p.RootFolder))

	return nil
}

// createResourceFolders creates the project's resource directories
// and adds a Git placeholder file to each directory.
func createResourceFolders(p ctypes.Project) error {
	items := []layout.Key{
		layout.FLDMeta,
		layout.FLDPrompts,
	}

	for _, item := range items {
		folder := filepath.Join(string(p.RootFolder), layout.Get(item))

		if err := files.CreateFolder(folder); err != nil {
			return errs.ErrScaffold
		}

		gitkeep.Write(folder)
	}

	return nil
}

// createSingleContextFolder creates the context directory for standalone
// and chaptered projects.
//
// It returns ErrNotApplicable if the project is parted.
func createSingleContextFolder(p ctypes.Project) error {
	if p.ProjectType.IsParted() {
		return errs.ErrNotApplicable
	}

	folder, err := p.Context(0)
	if err != nil {
		return errs.ErrScaffold
	}

	if err := files.CreateFolder(folder); err != nil {
		return errs.ErrScaffold
	}

	gitkeep.Write(folder)

	return nil
}

// createPartedContextFolders creates a context directory for each
// configured project part.
//
// It returns ErrNotApplicable if the project is not parted.
func createPartedContextFolders(p *ctypes.Project) error {
	if !p.ProjectType.IsParted() {
		return errs.ErrNotApplicable
	}

	for i := 1; i <= p.Parts; i++ {
		if err := AddPart(p, i); err != nil {
			return err
		}
	}

	return nil
}

// rollback removes the project directory if scaffolding fails.
func rollback(p *ctypes.Project, sclErr *error) {
	if *sclErr == nil {
		return
	}

	folder := string(p.RootFolder)

	if err := files.RemoveTree(folder); err != nil {
		terminal.Warning("Project rollback failed: %q", folder)
		return
	}

	terminal.Info("Project rolled back: %q", folder)
}
