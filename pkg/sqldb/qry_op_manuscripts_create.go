package sqldb

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// GetOpManuscriptsCreate returns all pending manuscript creation
// operations, ordered by relative path in descending order.
func GetOpManuscriptsCreate() ([]ctypes.Manuscript, error) {
	manuscripts := make([]ctypes.Manuscript, 0)

	query := `
		SELECT *
		FROM op_manuscripts_create
		ORDER BY relative_path DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&manuscripts,
		query,
	); err != nil {
		return manuscripts, err
	}

	if len(manuscripts) == 0 {
		return manuscripts, errs.ErrNotApplicable
	}

	return manuscripts, nil
}

// AddOpManuscriptCreate registers a pending manuscript creation operation.
func AddOpManuscriptCreate(manuscript ctypes.Manuscript) error {
	query := `
		INSERT INTO op_manuscripts_create (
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

// DeleteOpManuscriptCreate removes a pending manuscript creation operation.
func DeleteOpManuscriptCreate(m ctypes.Manuscript) error {
	query := `
		DELETE FROM op_manuscripts_create
		WHERE relative_path = ?
	`

	_, err := ActiveConn().Exec(query, m.RelativePath)

	return err
}
