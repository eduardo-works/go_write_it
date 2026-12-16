package layout

import "fmt"

// Get returns the value associated with the given key,
// optionally formatting it with the provided arguments.
func Get(key Key, args ...any) string {
	value, exists := valuesFolders[key]

	if !exists {
		value, exists = valuesLabels[key]
	}

	if !exists {
		value, exists = valuesOtherLabels[key]
	}

	if !exists {
		value, exists = valuesFiles[key]
	}

	if !exists {
		panic(fmt.Sprintf("unknown layout key: %q", key))
	}

	if len(args) > 0 {
		return fmt.Sprintf(value, args...)
	}

	return value
}

// Matches reports whether the name matches any known layout element.
func Matches(name string) bool {
	return MatchesFolder(name) || MatchesLabel(name) || MatchesOtherLabel(name)
}
