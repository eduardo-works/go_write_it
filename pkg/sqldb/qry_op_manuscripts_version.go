package sqldb

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// GetOpManuscriptsVersions returns all pending manuscript version operations.
func GetOpManuscriptsVersions() ([]ctypes.OpVerManuscript, error) {
	var operations []ctypes.OpVerManuscript

	query := `
		SELECT id, manuscript_id, title
		FROM op_manuscripts_version
		ORDER BY manuscript_id DESC
	`

	if err := sqlx.Select(
		ActiveConn(),
		&operations,
		query,
	); err != nil {
		return operations, err
	}

	if len(operations) == 0 {
		return operations, errs.ErrNotApplicable
	}

	return operations, nil
}

// AddOpManuscriptVersion registers a pending manuscript version operation.
func AddOpManuscriptVersion(manuscriptID int64, title string) error {
	query := `
		INSERT INTO op_manuscripts_version (
			manuscript_id,
			title
		) VALUES (?, ?)
	`

	_, err := ActiveConn().Exec(
		query,
		manuscriptID,
		title,
	)

	return err
}

// DeleteOpManuscriptVersion removes a pending manuscript version operation.
func DeleteOpManuscriptVersion(operation ctypes.OpVerManuscript) error {
	query := `
		DELETE FROM op_manuscripts_version
		WHERE id = ?
	`

	_, err := ActiveConn().Exec(query, operation.OpID)

	return err
}

// OpManuscriptVersionExists checks whether a manuscript already
// has a pending version operation.
func OpManuscriptVersionExists(manuscriptID int64) (bool, error) {
	var exists bool

	query := `
		SELECT EXISTS (
			SELECT 1
			FROM op_manuscripts_version
			WHERE manuscript_id = ?
		)
	`

	err := sqlx.Get(
		ActiveConn(),
		&exists,
		query,
		manuscriptID,
	)

	return exists, err
}
