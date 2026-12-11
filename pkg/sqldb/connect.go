package sqldb

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/terminal"
	"github.com/jmoiron/sqlx"
)

const DBFile = ".writeit_data"

var (
	rootFolder string
	file       string
	conn       *sqlx.DB
)

// Connect establishes the shared database connection
// and initializes its schema.
func Connect(folder string) {
	if conn != nil {
		return
	}

	path, err := filepath.Abs(folder)
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Fatal("Unable to resolve the project folder.")
		return
	}

	dbFile := filepath.Join(path, DBFile)

	connection, err := sqlx.Connect("sqlite", dbFile+"?_pragma=foreign_keys(1)")
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Fatal("Unable to connect to the project database.")
		return
	}

	conn = connection
	rootFolder = path
	file = dbFile

	if err := createSchema(); err != nil {
		Close()

		terminal.Debug("%v", err)
		terminal.Fatal("Unable to initialize the database schema.")
	}
}

// Close closes the shared database connection
// and resets the database state.
func Close() {
	if conn == nil {
		return
	}

	if err := conn.Close(); err != nil {
		terminal.Warning("Unable to close the project database.")
		terminal.Debug("%v", err)
	}

	conn = nil
	rootFolder = ""
	file = ""
}
