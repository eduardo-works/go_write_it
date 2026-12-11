package ensure

import (
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// NotEmpty trims whitespace and ensures the value is not empty.
func NotEmpty(value *string) error {
	*value = strings.TrimSpace(*value)

	if *value != "" {
		return nil
	}

	return errs.ErrEnsureNotEmpty
}

// Empty trims whitespace and ensures the value is empty.
func Empty(value *string) error {
	*value = strings.TrimSpace(*value)

	if *value == "" {
		return nil
	}

	*value = ""

	return errs.ErrEnsureEmpty
}
