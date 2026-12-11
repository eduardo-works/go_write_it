package ensure

import (
	"net/mail"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

// Email validates and normalizes an optional email address.
// An empty value is considered valid.
func Email(value *string) error {
	*value = strings.TrimSpace(*value)

	if *value == "" {
		return nil
	}

	address, err := mail.ParseAddress(*value)
	if err != nil {
		return errs.ErrEnsureEmail
	}

	*value = address.Address

	return nil
}
