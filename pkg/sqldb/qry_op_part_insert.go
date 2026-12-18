package sqldb

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// GetOpPartInserts returns all pending part insertion operations
// in descending part order, including their reference manuscripts.
func GetOpPartInserts() ([]ctypes.OpInsertPart, error) {
	var operations []ctypes.OpInsertPart

	query := `
		SELECT
			id,
			COALESCE(manuscript_id, 0) AS manuscript_id,
			part,
			context_folder
		FROM op_parts_insert
		ORDER BY id, part DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&operations,
		query,
	); err != nil {
		return nil, err
	}

	if len(operations) == 0 {
		return nil, errs.ErrNotApplicable
	}

	for i := range operations {
		if !operations[i].IsSplit() {
			continue
		}

		mscp, err := GetManuscript(operations[i].ManuscriptID)
		if err != nil {
			return nil, err
		}

		operations[i].Manuscript = mscp
	}

	return operations, nil
}

// GetOpPartInsertRenames returns all manuscript renames associated
// with the given part insertion operation.
//
// Renames are ordered by original part, index and version in
// descending order to prevent conflicts during processing.
func GetOpPartInsertRenames(oip ctypes.OpInsertPart) ([]ctypes.OpInsertPartRename, error) {
	var renames []ctypes.OpInsertPartRename

	query := `
		SELECT r.*
		FROM op_parts_insert_rename AS r
		INNER JOIN manuscripts AS m
			ON m.id = r.manuscript_id
		WHERE r.operation_id = ?
		ORDER BY m.part DESC, m.file_index DESC, m.version DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&renames,
		query,
		oip.ID,
	); err != nil {
		return nil, err
	}

	if len(renames) == 0 {
		return nil, errs.ErrNotApplicable
	}

	for i := range renames {
		mscp, err := GetManuscript(renames[i].ManuscriptID)
		if err != nil {
			return nil, err
		}

		renames[i].Manuscript = mscp
		renames[i].Operation = oip
	}

	return renames, nil
}

// AddOpPartInsert registers a part insertion operation and assigns
// the generated database ID to the provided operation.
func AddOpPartInsert(o *ctypes.OpInsertPart) error {
	query := `
		INSERT INTO op_parts_insert (
			manuscript_id,
			part,
			context_folder
		) VALUES (
			NULLIF(:manuscript_id, 0),
			:part,
			:context_folder
		)
	`

	result, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		o,
	)
	if err != nil {
		return err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return err
	}

	o.ID = id

	return nil
}

// AddOpPartInsertRename registers a manuscript rename associated
// with a part insertion operation.
func AddOpPartInsertRename(o ctypes.OpInsertPartRename) error {
	query := `
		INSERT INTO op_parts_insert_rename (
			operation_id,
			manuscript_id,
			part,
			file_index
		) VALUES (
			:operation_id,
			:manuscript_id,
			:part,
			:file_index
		)
	`

	_, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		o,
	)

	return err
}

// DeleteOpPartInsertRename removes an individual manuscript rename
// associated with a part insertion operation.
func DeleteOpPartInsertRename(oipr ctypes.OpInsertPartRename) error {
	query := `
		DELETE FROM op_parts_insert_rename
		WHERE id = ?
	`

	_, err := ActiveConn().Exec(query, oipr.ID)

	return err
}

// DeleteOpPartInsert removes the given part insertion operation.
func DeleteOpPartInsert(oip ctypes.OpInsertPart) error {
	query := `
		DELETE FROM op_parts_insert
		WHERE id = ?
	`

	_, err := ActiveConn().Exec(query, oip.ID)

	return err
}
