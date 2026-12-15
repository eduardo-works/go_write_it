package sqldb

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
	"github.com/eduardo-works/go_writeit/pkg/terminal"
)

// StartTransaction starts a new database transaction.
func StartTransaction() error {
	if conn == nil {
		terminal.Error("The database connection is closed.")
		return errs.ErrDBTransaction
	}

	if trans != nil {
		terminal.Error("A transaction is already active.")
		return errs.ErrDBTransaction
	}

	tx, err := conn.Beginx()
	if err != nil {
		terminal.Debug("%v", err)
		return errs.ErrDBTransaction
	}

	trans = tx

	return nil
}

// Commit commits the active database transaction.
func Commit() error {
	if conn == nil {
		terminal.Error("The database connection is closed.")
		return errs.ErrDBTransaction
	}

	if trans == nil {
		terminal.Error("There is no active transaction.")
		return errs.ErrDBTransaction
	}

	err := trans.Commit()
	trans = nil

	if err != nil {
		terminal.Debug("%v", err)
		return errs.ErrDBTransaction
	}

	return nil
}

// Rollback rolls back the active database transaction.
func Rollback() error {
	if trans == nil {
		return nil
	}

	err := trans.Rollback()
	trans = nil

	if err != nil {
		terminal.Debug("Failed to rollback %v", err)
		return errs.ErrDBTransaction
	}

	return nil
}
