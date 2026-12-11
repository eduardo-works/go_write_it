package errs

import (
	"errors"
	"fmt"
)

var (
	ErrEnsure = errors.New("")

	ErrEnsureContextFolder    = fmt.Errorf("must be a context folder%w", ErrEnsure)
	ErrEnsureDate             = fmt.Errorf("must be a date(YYYY-MM-DD)%w", ErrEnsure)
	ErrEnsureEmail            = fmt.Errorf("must be an email%w", ErrEnsure)
	ErrEnsureEmpty            = fmt.Errorf("must be empty%w", ErrEnsure)
	ErrEnsureExists           = fmt.Errorf("must exist%w", ErrEnsure)
	ErrEnsureExpand           = fmt.Errorf("failed to expand path%w", ErrEnsure)
	ErrEnsureFolder           = fmt.Errorf("must be a folder%w", ErrEnsure)
	ErrEnsureLessThan         = fmt.Errorf("must be less than the specified limit%w", ErrEnsure)
	ErrEnsureNotEmpty         = fmt.Errorf("cannot be empty%w", ErrEnsure)
	ErrEnsureNotNegative      = fmt.Errorf("cannot be negative%w", ErrEnsure)
	ErrEnsurePartsNotZero     = fmt.Errorf("project must have parts%w", ErrEnsure)
	ErrEnsurePartsZero        = fmt.Errorf("project cannot have parts%w", ErrEnsure)
	ErrEnsurePhone            = fmt.Errorf("must be a phone number%w", ErrEnsure)
	ErrEnsureProjectCandidate = fmt.Errorf("must be a project folder candidate%w", ErrEnsure)
	ErrEnsureProjectFolder    = fmt.Errorf("must be a project folder%w", ErrEnsure)
	ErrEnsureProjectType      = fmt.Errorf("must be a project type%w", ErrEnsure)
	ErrEnsureResourceFolder   = fmt.Errorf("must be a resource folder%w", ErrEnsure)
)
