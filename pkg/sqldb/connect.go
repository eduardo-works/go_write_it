package sqldb

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ensure"
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
	"github.com/jmoiron/sqlx"
	_ "modernc.org/sqlite"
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

// Create creates a new project database and initializes its schema.
// It fails if the database already exists or a connection is active.
// The database connection is closed before returning.
func Create(folder string) error {
	if conn != nil {
		terminal.Warning("A database connection is already active.")
		return errs.ErrDBCreate
	}

	if err := ensure.IsFolder(&folder); err != nil {
		return errs.ErrDBCreate
	}

	dbFile := filepath.Join(folder, DBFile)

	if err := ensure.NotExists(&dbFile); err != nil {
		return errs.ErrDBCreate
	}

	connection, err := sqlx.Connect("sqlite", dbFile+"?_pragma=foreign_keys(1)")
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("Unable to create the project database.")
		return errs.ErrDBCreate
	}

	conn = connection
	rootFolder = folder
	file = dbFile

	defer Close()

	if err := createSchema(); err != nil {
		terminal.Debug("%v", err)
		terminal.Warning("Unable to initialize the database schema.")
		return errs.ErrDBCreate
	}

	return nil
}
