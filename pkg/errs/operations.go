package errs

import "errors"

var (
	ErrOpMsCreateFailure  = errors.New("manuscript create failure")
	ErrOpMsInsertFailure  = errors.New("manuscript insert failure")
	ErrOpMsVersionFailure = errors.New("manuscript version failure")
	ErrOpNotProcessed     = errors.New("not processed")
	ErrOpPImportFailure   = errors.New("project import failure")
)
