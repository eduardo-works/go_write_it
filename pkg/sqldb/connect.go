package sqldb

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/terminal"
	"github.com/jmoiron/sqlx"
)

const DBFile = ".writeit_data"

// Connect establishes a connection to the project database
// and initializes its schema.
func (db *DB) Connect(folder string) bool {
	if db.conn != nil {
		return true
	}

	db.rootFolder = folder
	db.file = filepath.Join(folder, DBFile)

	conn, err := sqlx.Connect("sqlite", db.file+"?_pragma=foreign_keys(1)")
	if err != nil {
		terminal.Error("Unable to connect to the project database.")
		terminal.Debug("%v", err)
		return false
	}

	db.conn = conn

	if err := db.createSchema(); err != nil {
		_ = db.conn.Close()
		db.conn = nil

		terminal.Error("Unable to initialize the database tables.")
		terminal.Debug("%v", err)
		return false
	}

	return true
}
