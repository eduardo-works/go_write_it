package sqldb

import (
	"database/sql"
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/jmoiron/sqlx"
)

// CreateProject inserts a new project into the database.
func CreateProject(project ctypes.Project) error {
	query := `
		INSERT INTO projects (
			id,
			root_folder,
			title,
			slug,
			project_type,
			parts,
			author,
			email,
			phone,
			created_at,
			updated_at
		) VALUES (
			1,
			:root_folder,
			:title,
			:slug,
			:project_type,
			:parts,
			:author,
			:email,
			:phone,
			:created_at,
			:updated_at
		)
	`

	_, err := sqlx.NamedExec(
		ActiveConn(),
		query,
		project,
	)

	return err
}

// GetProject returns the project stored in the database.
//
// Returns errs.ErrProjectNotFound if no project exists.
func GetProject() (ctypes.Project, error) {
	var project ctypes.Project

	query := `
		SELECT *
		FROM projects
		WHERE id = 1
	`

	err := sqlx.Get(
		ActiveConn(),
		&project,
		query,
	)

	if errors.Is(err, sql.ErrNoRows) {
		return project, errs.ErrProjectNotFound
	}

	return project, err
}

// IncrementProjectParts increases the project's total number of parts
// by the given amount.
func IncrementProjectParts(amount int) error {
	query := `
		UPDATE projects
		SET parts = parts + ?
		WHERE id = 1
	`

	_, err := ActiveConn().Exec(query, amount)

	return err
}
