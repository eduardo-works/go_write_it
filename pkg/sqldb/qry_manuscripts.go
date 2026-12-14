package sqldb

import (
	"database/sql"
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// GetManuscript returns the manuscript matching the given ID.
func GetManuscript(id int64) (ctypes.Manuscript, error) {
	var manuscript ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE id = ?
	`

	err := conn.Get(
		&manuscript,
		query,
		id,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return manuscript, errs.ErrManuscriptNotFound
	}

	return manuscript, err
}

// CreateManuscript inserts a new manuscript into the database.
func CreateManuscript(manuscript ctypes.Manuscript) error {
	query := `
		INSERT INTO manuscripts (
			root_folder,
			context_folder,
			full_path,
			relative_path,
			base_name,
			title,
			slug,
			project_type,
			context,
			part,
			file_index,
			version,
			created_at,
			updated_at
		) VALUES (
			:root_folder,
			:context_folder,
			:full_path,
			:relative_path,
			:base_name,
			:title,
			:slug,
			:project_type,
			:context,
			:part,
			:file_index,
			:version,
			:created_at,
			:updated_at
		)
	`

	_, err := conn.NamedExec(query, manuscript)

	return err
}

// ActiveManuscriptSlugExists checks whether a slug is already used
// by the latest version of another manuscript in the same context.
func ActiveManuscriptSlugExists(m ctypes.Manuscript) (bool, error) {
	query := `
		SELECT EXISTS (
			SELECT 1
			FROM manuscripts AS m
			WHERE m.context = ?
			  AND m.slug = ?
			  AND m.file_index != ?
			  AND m.version = (
				SELECT MAX(v.version)
				FROM manuscripts AS v
				WHERE v.context = m.context
				  AND v.file_index = m.file_index
			  )
		)
	`

	var exists bool

	err := conn.Get(
		&exists,
		query,
		m.Context,
		m.Slug,
		m.Index,
	)

	return exists, err
}

// GetManuscriptFromRelativePath returns the manuscript matching
// the given relative path.
func GetManuscriptFromRelativePath(relativePath string) (ctypes.Manuscript, error) {
	var manuscript ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE relative_path = ?
	`

	err := conn.Get(
		&manuscript,
		query,
		relativePath,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return manuscript, errs.ErrManuscriptNotFound
	}

	return manuscript, err
}

// GetLatestManuscript returns the highest version of a manuscript
// within the given context and index.
func GetLatestManuscript(context string, index int) (ctypes.Manuscript, error) {
	var manuscript ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE context = ?
		  AND file_index = ?
		ORDER BY version DESC
		LIMIT 1
	`

	err := conn.Get(
		&manuscript,
		query,
		context,
		index,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return manuscript, errs.ErrManuscriptNotFound
	}

	return manuscript, err
}
