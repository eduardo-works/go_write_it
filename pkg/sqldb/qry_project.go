package sqldb

import (
	"database/sql"
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// GetProject returns the project stored in the database.
//
// Returns sql.ErrNoRows if no project exists.
func GetProject() (ctypes.Project, error) {
	var project ctypes.Project

	query := `
		SELECT *
		FROM projects
		WHERE id = 1
	`

	err := conn.Get(&project, query)

	if errors.Is(err, sql.ErrNoRows) {
		return project, errs.ErrProjectNotFound
	}

	return project, err
}
