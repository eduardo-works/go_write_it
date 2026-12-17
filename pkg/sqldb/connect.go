package sqldb

import (
	"path/filepath"

	"github.com/eduardo-works/go_writeit/pkg/ctypes"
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
	trans      *sqlx.Tx
)

// Connect resolves the project root folder, establishes the shared
// database connection and initializes its schema.
func Connect(path string) {
	if conn != nil {
		return
	}

	root := ctypes.RootFolder(path)

	if err := root.Resolve(); err != nil {
		terminal.Fatal("Unable to resolve the project root folder.")
		return
	}

	dbFile := filepath.Join(string(root), DBFile)

	if err := ensure.IsFile(&dbFile); err != nil {
		terminal.Fatal("Unable to locate the project database.")
		return
	}

	connection, err := sqlx.Connect("sqlite", dbFile+"?_pragma=foreign_keys(1)")
	if err != nil {
		terminal.Debug("%v", err)
		terminal.Fatal("Unable to connect to the project database.")
		return
	}

	connection.SetMaxOpenConns(1)
	connection.SetMaxIdleConns(1)

	conn = connection
	rootFolder = string(root)
	file = dbFile

	if err := createSchema(); err != nil {
		Close()

		terminal.Debug("%v", err)
		terminal.Fatal("Unable to initialize the database schema.")
	}
}

// Close rolls back any active transaction, closes the shared
// database connection and resets the database state.
func Close() {
	if err := Rollback(); err != nil {
		terminal.Warning("Unable to roll back the active transaction.")
	}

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
// The database connection remains open on success.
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

	connection.SetMaxOpenConns(1)
	connection.SetMaxIdleConns(1)

	conn = connection
	rootFolder = folder
	file = dbFile

	if err := createSchema(); err != nil {
		Close()

		terminal.Debug("%v", err)
		terminal.Error("Unable to initialize the database schema.")
		return errs.ErrDBCreate
	}

	return nil
}

// ActiveConn returns the active transaction or database connection.
// It returns nil if no connection is available.
func ActiveConn() sqlx.Ext {
	if trans != nil {
		return trans
	}

	if conn == nil {
		return nil
	}

	return conn
}
