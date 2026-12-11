package ensure

import (
	"strings"
	"time"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

const dateLayout = "2006-01-02"

// Date validates and normalizes a date in YYYY-MM-DD format.
// An empty value is replaced with the current date.
func Date(value *string) error {
	*value = strings.TrimSpace(*value)

	if *value == "" {
		*value = Today()
		return nil
	}

	if _, err := time.Parse(dateLayout, *value); err != nil {
		return errs.ErrEnsureDate
	}

	return nil
}

// Today returns the current local date in YYYY-MM-DD format.
func Today() string {
	return time.Now().Format(dateLayout)
}
