package errs

import "errors"

var (
	ErrDBConnectionFailure = errors.New("DB Connection Failure")
)
