package errs

import "errors"

var (
	ErrDBConnectionFailure = errors.New("DB Connection Failure")
	ErrDBCreate            = errors.New("DB creation Failure")
)
