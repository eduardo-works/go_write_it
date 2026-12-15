package errs

import "errors"

var (
	ErrDBConnectionFailure = errors.New("DB Connection Failure")
	ErrDBCreate            = errors.New("DB creation Failure")
	ErrDBTransaction       = errors.New("transaction failure")
	ErrManuscriptNotFound  = errors.New("manuscript not found")
	ErrProjectNotFound     = errors.New("project not found")
)
