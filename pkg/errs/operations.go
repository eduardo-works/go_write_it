package errs

import "errors"

var (
	ErrOpMsCreateFailure  = errors.New("manuscript create failure")
	ErrOpMsDeleteFailure  = errors.New("manuscript delete failure")
	ErrOpMsInsertFailure  = errors.New("manuscript insert failure")
	ErrOpMsVersionFailure = errors.New("manuscript version failure")
	ErrOpNotProcessed     = errors.New("not processed")
	ErrOpPAAdd            = errors.New("part add failure")
	ErrOpPAInsertFailure  = errors.New("part insert failure")
	ErrOpPAssemble        = errors.New("project assemble failure")
	ErrOpPImportFailure   = errors.New("project import failure")
)
