package sqldb

import (
	"embed"
	"io/fs"
)

//go:embed sql/*.sql
var sqlFiles embed.FS

// createSchema executes the SQL files to initialize the database.
func (db *DB) createSchema() error {
	files, err := fs.Glob(sqlFiles, "sql/*.sql")
	if err != nil {
		return err
	}

	for _, filename := range files {
		query, err := sqlFiles.ReadFile(filename)
		if err != nil {
			return err
		}

		if _, err := db.conn.Exec(string(query)); err != nil {
			return err
		}
	}

	return nil
}
