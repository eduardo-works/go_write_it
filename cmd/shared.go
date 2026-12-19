package main

import (
	"github.com/eduardo-works/go_writeit/pkg/ctypes"
	"github.com/eduardo-works/go_writeit/pkg/sqldb"
)

// openDatabase resolves the project root folder and establishes
// a connection to the project database.
func openDatabase(path string) error {
	rootFolder := ctypes.RootFolder(path)

	if err := rootFolder.Resolve(); err != nil {
		return err
	}

	sqldb.Connect(string(rootFolder))

	return nil
}
