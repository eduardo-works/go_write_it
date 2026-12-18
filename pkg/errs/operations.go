package errs

import "errors"

var (
	ErrOpMsCreateFailure  = errors.New("manuscript create failure")
	ErrOpMsInsertFailure  = errors.New("manuscript insert failure")
	ErrOpMsVersionFailure = errors.New("manuscript version failure")
	ErrOpNotProcessed     = errors.New("not processed")
	ErrOpPAInsertFailure  = errors.New("part insert failure")
	ErrOpPImportFailure   = errors.New("project import failure")
)
