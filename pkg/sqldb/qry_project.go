package sqldb

import (
	"database/sql"
	"errors"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// CreateProject creates a project into the database.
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

	_, err := conn.NamedExec(query, project)

	return err
}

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
