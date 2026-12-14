package sqldb

import "github.com/eduardo-works/go_writeit/pkg/ctypes"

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
