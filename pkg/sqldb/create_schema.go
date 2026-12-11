package sqldb

import (
	"embed"
	"io/fs"
)

//go:embed sql/*.sql
var sqlFiles embed.FS

// createSchema executes the SQL files to initialize the database schema.
func createSchema() error {
	files, err := fs.Glob(sqlFiles, "sql/*.sql")
	if err != nil {
		return err
	}

	tx, err := conn.Beginx()
	if err != nil {
		return err
	}

	defer tx.Rollback()

	for _, filename := range files {
		query, err := sqlFiles.ReadFile(filename)
		if err != nil {
			return err
		}

		if _, err := tx.Exec(string(query)); err != nil {
			return err
		}
	}

	return tx.Commit()
}
