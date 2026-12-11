package ensure

import (
	"regexp"
	"strings"

	"github.com/eduardo-works/go_writeit/pkg/errs"
)

var regexPhone = regexp.MustCompile(`^\+?[0-9]+$`)

// Phone validates and normalizes an optional phone number.
// Digits are grouped in sets of three from right to left.
// An empty value is considered valid.
func Phone(value *string) error {
	*value = strings.TrimSpace(*value)

	if *value == "" {
		return nil
	}

	number := strings.Join(strings.Fields(*value), "")

	if !regexPhone.MatchString(number) {
		return errs.ErrEnsurePhone
	}

	hasPrefix := strings.HasPrefix(number, "+")
	number = strings.TrimPrefix(number, "+")

	if !hasPrefix && len(number)%3 != 0 {
		return errs.ErrEnsurePhone
	}

	groups := []string{}

	for len(number) > 3 {
		i := len(number) - 3
		groups = append([]string{number[i:]}, groups...)
		number = number[:i]
	}

	if hasPrefix {
		number = "+" + number
	}

	groups = append([]string{number}, groups...)
	*value = strings.Join(groups, " ")

	return nil
}
