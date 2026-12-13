package ensure

import (
	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// NotNegative ensures the value is greater than or equal to zero.
func NotNegative(value *int) error {
	if *value >= 0 {
		return nil
	}

	*value = 0

	return errs.ErrEnsureNotNegative
}

// Positive ensures the value is strictly greater than zero.
func Positive(value *int) error {
	if *value > 0 {
		return nil
	}

	*value = 0

	return errs.ErrEnsurePositive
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

// Version ensures the manuscript version is between 1 and 99, inclusive.
func Version(value *int) error {
	if err := Positive(value); err != nil {
		return errs.ErrEnsureVersion
	}

	if err := LessThan(value, 100); err != nil {
		return errs.ErrEnsureVersion
	}

	return nil
}
