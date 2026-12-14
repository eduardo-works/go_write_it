package errs

import "errors"

var (
	ErrOpMsCreateFailure  = errors.New("manuscript create failure")
	ErrOpMsVersionFailure = errors.New("manuscript version failure")
	ErrOpNotProcessed     = errors.New("not processed")
)
