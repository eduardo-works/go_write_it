package ensure

import "github.com/eduardo-works/go_writeit/pkg/errs"

// NotNegative ensures the value is greater than or equal to zero.
func NotNegative(value *int) error {
	if *value >= 0 {
		return nil
	}

	*value = 0

	return errs.ErrEnsureNotNegative
}

// LessThan ensures the value is non-negative and strictly less than the limit.
func LessThan(value *int, limit int) error {
	if err := NotNegative(value); err != nil {
		return err
	}

	if *value < limit {
		return nil
	}

	*value = 0

	return errs.ErrEnsureLessThan
}
