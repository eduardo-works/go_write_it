package sqldb

import (
	"database/sql"
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// GetHighestRevision returns the manuscript with the highest index
// and version within the specified context.
//
// If index is zero, all indexes are considered.
// Otherwise, only revisions of the specified index are considered.
//
// Returns errs.ErrManuscriptNotFound if no manuscript is found.
func GetHighestRevision(context string, index int) (ctypes.Manuscript, error) {
	var manuscript ctypes.Manuscript

	query := `
		SELECT *
		FROM manuscripts
		WHERE context = ?
	`

	args := []any{context}

	if index != 0 {
		query += ` AND file_index = ?`
		args = append(args, index)
	}

	query += `
		ORDER BY file_index DESC, version DESC
		LIMIT 1
	`

	err := sqlx.Get(
		ActiveConn(),
		&manuscript,
		query,
		args...,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return manuscript, errs.ErrManuscriptNotFound
	}

	return manuscript, err
}
