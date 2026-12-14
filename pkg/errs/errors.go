package errs

import "errors"

var (
	ErrNotApplicable = errors.New("not applicable")
	ErrNotChild      = errors.New("not a child")
)
