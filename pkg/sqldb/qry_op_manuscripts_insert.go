package sqldb

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// GetOpManuscriptInserts returns all pending manuscript insertion operations.
func GetOpManuscriptInserts() ([]ctypes.OpInsertManuscript, error) {
	var operations []ctypes.OpInsertManuscript

	query := `
		SELECT *
		FROM op_manuscripts_insert
		ORDER BY context ASC, file_index DESC
	`

	if err := conn.Select(&operations, query); err != nil {
		return operations, err
	}

	if len(operations) == 0 {
		return operations, errs.ErrNotApplicable
	}

	return operations, nil
}

// GetOpManuscriptInsertRenames returns all pending manuscript
// rename operations ordered by the insertion relative path.
func GetOpManuscriptInsertRenames(ctypes.OpInsertManuscript) ([]ctypes.OpInsertManuscriptRename, error) {
	query := `
		SELECT r.*
		FROM op_manuscripts_insert_rename AS r
		INNER JOIN op_manuscripts_insert AS o
			ON o.id = r.operation_id
		ORDER BY o.relative_path DESC
	`

	var items []ctypes.OpInsertManuscriptRename

	if err := conn.Select(&items, query); err != nil {
		return nil, err
	}

	if len(items) == 0 {
		return nil, errs.ErrNotApplicable
	}

	return items, nil
}

// AddOpManuscriptInsert registers a pending manuscript insertion operation.
func AddOpManuscriptInsert(m *ctypes.OpInsertManuscript) error {
	query := `
		INSERT INTO op_manuscripts_insert (
			reference_id,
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
			version
		) VALUES (
			:reference_id,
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
			:version
		)
	`

	result, err := conn.NamedExec(query, m)
	if err != nil {
		return err
	}

	m.ID, err = result.LastInsertId()

	return err
}

// AddOpManuscriptInsertRename registers a manuscript to be renamed
// during a pending manuscript insertion operation.
func AddOpManuscriptInsertRename(i ctypes.OpInsertManuscript, m ctypes.Manuscript) error {
	query := `
		INSERT INTO op_manuscripts_insert_rename (
			operation_id,
			manuscript_id
		) VALUES (?, ?)
	`

	_, err := conn.Exec(
		query,
		i.ID,
		m.ID,
	)

	return err
}

// DeleteOpManuscriptInsert deletes a pending manuscript insertion operation.
func DeleteOpManuscriptInsert(m ctypes.OpInsertManuscript) error {
	query := `
		DELETE FROM op_manuscripts_insert
		WHERE id = ?
	`

	_, err := conn.Exec(query, m.ID)

	return err
}

// DeleteOpManuscriptInsertRename deletes a pending manuscript rename operation.
func DeleteOpManuscriptInsertRename(m ctypes.OpInsertManuscriptRename) error {
	query := `
		DELETE FROM op_manuscripts_insert_rename
		WHERE id = ?
	`

	_, err := conn.Exec(query, m.ID)

	return err
}
