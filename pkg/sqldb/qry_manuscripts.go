package sqldb

import (
	"database/sql"
	"errors"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// GetManuscript returns the manuscript matching the given ID.
func GetManuscript(id int64) (ctypes.Manuscript, error) {
	var manuscript ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE id = ?
	`

	err := sqlx.Get(
		ActiveConn(),
		&manuscript,
		query,
		id,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return manuscript, errs.ErrManuscriptNotFound
	}

	return manuscript, err
}

// GetManuscripts returns all manuscripts ordered by their relative paths.
func GetManuscripts() ([]ctypes.Manuscript, error) {
	var manuscripts []ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		ORDER BY relative_path ASC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
	); err != nil {
		return nil, err
	}

	if len(manuscripts) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// GetManuscriptsWithIndexHigher returns all manuscripts following the
// reference manuscript within the same part of a split operation.
func GetManuscriptsWithIndexHigher(opip ctypes.OpInsertPart) ([]ctypes.Manuscript, error) {
	if !opip.IsSplit() {
		return nil, errs.ErrNotApplicable
	}

	m := opip.Manuscript

	var manuscripts []ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE context = ?
		  AND file_index > ?
		ORDER BY file_index ASC, version ASC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
		m.Context,
		m.Index,
	); err != nil {
		return nil, err
	}

	if len(manuscripts) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return manuscripts, nil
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

	_, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		manuscript,
	)

	return err
}

// UpdateManuscript updates the non-empty fields of an existing
// manuscript and refreshes its modification date.
func UpdateManuscript(manuscript ctypes.Manuscript) error {
	var fields []string

	manuscript.UpdatedAt = ensure.Today()
	fields = append(fields, "updated_at = :updated_at")

	if manuscript.RootFolder != "" {
		fields = append(fields, "root_folder = :root_folder")
	}

	if manuscript.ContextFolder != "" {
		fields = append(fields, "context_folder = :context_folder")
	}

	if manuscript.FullPath != "" {
		fields = append(fields, "full_path = :full_path")
	}

	if manuscript.RelativePath != "" {
		fields = append(fields, "relative_path = :relative_path")
	}

	if manuscript.BaseName != "" {
		fields = append(fields, "base_name = :base_name")
	}

	if manuscript.Title != "" {
		fields = append(fields, "title = :title")
	}

	if manuscript.Slug != "" {
		fields = append(fields, "slug = :slug")
	}

	if manuscript.ProjectType != "" {
		fields = append(fields, "project_type = :project_type")
	}

	if manuscript.Context != "" {
		fields = append(fields, "context = :context")
	}

	if manuscript.Part > 0 {
		fields = append(fields, "part = :part")
	}

	if manuscript.Index > 0 {
		fields = append(fields, "file_index = :file_index")
	}

	if manuscript.Version > 0 {
		fields = append(fields, "version = :version")
	}

	query := "UPDATE manuscripts SET " +
		strings.Join(fields, ", ") +
		" WHERE id = :id"

	_, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		manuscript,
	)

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

	err := sqlx.Get(
		ActiveConn(),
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

	err := sqlx.Get(
		ActiveConn(),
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

	err := sqlx.Get(
		ActiveConn(),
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

// GetManuscriptsAfterIndex returns all manuscripts within a context
// whose index is greater than the given index, in descending order.
func GetManuscriptsAfterIndex(context string, index int) ([]ctypes.Manuscript, error) {
	manuscripts := make([]ctypes.Manuscript, 0)

	query := `
		SELECT *
		FROM manuscripts
		WHERE context = ?
		  AND file_index > ?
		ORDER BY file_index DESC, version DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
		context,
		index,
	); err != nil {
		return manuscripts, err
	}

	if len(manuscripts) == 0 {
		return manuscripts, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// GetManuscriptsByContext returns all manuscripts within the given
// context, ordered by index and version in descending order.
func GetManuscriptsByContext(context string) ([]ctypes.Manuscript, error) {
	var manuscripts []ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE context = ?
		ORDER BY file_index DESC, version DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
		context,
	); err != nil {
		return nil, err
	}

	if len(manuscripts) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// GetLatestManuscriptsByContext returns the latest version
// of each manuscript in the given context, ordered by index.
func GetLatestManuscriptsByContext(context string) ([]ctypes.Manuscript, error) {
	var manuscripts []ctypes.Manuscript

	query := `
		SELECT m.*
		FROM manuscripts AS m
		WHERE m.context = ?
			AND m.version = (
				SELECT MAX(v.version)
				FROM manuscripts AS v
				WHERE v.context = m.context
					AND v.file_index = m.file_index
			)
		ORDER BY m.file_index ASC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
		context,
	); err != nil {
		return nil, err
	}

	if len(manuscripts) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// ContextHasManuscripts reports whether the given context
// contains any registered manuscripts.
func ContextHasManuscripts(context string) (bool, error) {
	var exists bool

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM manuscripts
			WHERE context = ?
		)
	`

	err := sqlx.Get(
		ActiveConn(),
		&exists,
		query,
		context,
	)

	return exists, err
}

// UpdateManuscriptRename updates the location and numbering
// of an existing manuscript.
func UpdateManuscriptRename(m ctypes.Manuscript) error {
	query := `
		UPDATE manuscripts
		SET
			context_folder = :context_folder,
			full_path = :full_path,
			relative_path = :relative_path,
			base_name = :base_name,
			context = :context,
			part = :part,
			file_index = :file_index
		WHERE id = :id
	`

	_, err := sqlx.NamedExec(ActiveConn(), query, m)

	return err
}

// DeleteManuscript removes the given manuscript from the database.
func DeleteManuscript(m ctypes.Manuscript) error {
	query := `
		DELETE FROM manuscripts
		WHERE id = ?
	`

	_, err := ActiveConn().Exec(query, m.ID)

	return err
}

// UpdateManuscriptDates updates the creation and modification
// dates of an existing manuscript.
func UpdateManuscriptDates(m ctypes.Manuscript) error {
	query := `
		UPDATE manuscripts
		SET
			created_at = :created_at,
			updated_at = :updated_at
		WHERE id = :id
	`

	_, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		m,
	)

	return err
}

// UpdateProjectCreationDate updates the historical creation date
// of the current project.
func UpdateProjectCreationDate(date string) error {
	query := `
		UPDATE projects
		SET created_at = ?
		WHERE id = 1
	`

	_, err := ActiveConn().Exec(query, date)

	return err
}
