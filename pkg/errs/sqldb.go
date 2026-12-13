package errs

import "errors"

var (
	ErrDBConnectionFailure = errors.New("DB Connection Failure")
	ErrDBCreate            = errors.New("DB creation Failure")
	ErrManuscriptNotFound  = errors.New("manuscript not found")
	ErrProjectNotFound     = errors.New("project not found")
)
