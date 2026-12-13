package errs

import "errors"

var (
	ErrOpMsCreateFailure = errors.New("manuscript create failure")
	ErrOpNotProcessed    = errors.New("not processed")
)
