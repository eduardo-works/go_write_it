package resolver

import (
	"fmt"
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
)

// ResolveManuscriptPaths resolves the manuscript filename and paths
// from its project context, reference and slug.
//
// Existing path values are ignored and replaced.
func ResolveManuscriptPaths(m *ctypes.Manuscript) error {
	if err := ensure.ManuscriptBase(m); err != nil {
		return err
	}

	if err := ensure.IndexAndProjectType(&m.ProjectType, &m.Index); err != nil {
		return err
	}

	if err := ensure.Version(&m.Version); err != nil {
		return err
	}

	if err := resolveStandaloneName(m); err != nil {
		return err
	}

	if err := resolveChapteredName(m); err != nil {
		return err
	}

	if err := resolvePartedName(m); err != nil {
		return err
	}

	m.FullPath = filepath.Join(m.ContextFolder, m.BaseName)

	relativePath, err := filepath.Rel(m.RootFolder, m.FullPath)
	if err != nil {
		return err
	}

	m.RelativePath = relativePath

	return nil
}

// ResolveLegacyManuscriptPaths reconstructs manuscript paths from
// historical metadata and the current project structure.
func ResolveLegacyManuscriptPaths(
	p *ctypes.Project,
	m *ctypes.Manuscript,
) error {
	m.ProjectType = p.ProjectType
	m.RootFolder = string(p.RootFolder)

	contextFolder, err := p.Context(m.Part)
	if err != nil {
		return err
	}

	m.ContextFolder = contextFolder
	m.Context = filepath.Base(contextFolder)

	if err := resolveStandaloneName(m); err != nil {
		return err
	}

	if err := resolveChapteredName(m); err != nil {
		return err
	}

	if err := resolvePartedName(m); err != nil {
		return err
	}

	m.FullPath = filepath.Join(m.ContextFolder, m.BaseName)

	relativePath, err := filepath.Rel(m.RootFolder, m.FullPath)
	if err != nil {
		return err
	}

	m.RelativePath = relativePath

	return nil
}

// resolveStandaloneName resolves the filename of a standalone manuscript.
func resolveStandaloneName(m *ctypes.Manuscript) error {
	if !m.ProjectType.IsStandalone() {
		return nil
	}

	m.BaseName = fmt.Sprintf(
		"v%02d_%s.md",
		m.Version,
		m.Slug,
	)

	return nil
}

// resolveChapteredName resolves the filename of a chaptered manuscript.
func resolveChapteredName(m *ctypes.Manuscript) error {
	if !m.ProjectType.IsChaptered() {
		return nil
	}

	m.BaseName = fmt.Sprintf(
		"i%04d_v%02d_%s.md",
		m.Index,
		m.Version,
		m.Slug,
	)

	return nil
}

// resolvePartedName resolves the filename of a parted manuscript.
func resolvePartedName(m *ctypes.Manuscript) error {
	if !m.ProjectType.IsParted() {
		return nil
	}

	m.BaseName = fmt.Sprintf(
		"p%02d_i%04d_v%02d_%s.md",
		m.Part,
		m.Index,
		m.Version,
		m.Slug,
	)

	return nil
}
