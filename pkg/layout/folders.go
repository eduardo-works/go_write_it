package layout

import "fmt"

const (
	FLDMeta       Key = "fld_meta"
	FLDPrompts    Key = "fld_prompts"
	FLDStandalone Key = "fld_standalone"
	FLDChaptered  Key = "fld_chaptered"
	FLDParted     Key = "fld_parted"
)

var values = map[Key]string{
	FLDMeta:       "meta",
	FLDPrompts:    "prompts",
	FLDStandalone: "texto",
	FLDChaptered:  "capitulos",
	FLDParted:     "parte_%02d",
}

// Get returns the value associated with the key,
// optionally formatting it with the provided arguments.
func (k Key) Get(args ...any) string {
	value, exists := values[k]

	if !exists {
		panic(fmt.Sprintf("unknown layout key: %q", k))
	}

	if len(args) > 0 {
		return fmt.Sprintf(value, args...)
	}

	return value
}

// Matches reports whether the name matches any known layout element.
func Matches(name string) bool {
	return MatchesFolder(name)
}

// MatchesFolder reports whether the name matches a known project folder.
func MatchesFolder(name string) bool {
	return MatchesResource(name) || MatchesContext(name)
}

// MatchesResource reports whether the name matches a resource folder.
func MatchesResource(name string) bool {
	return name == FLDMeta.Get() || name == FLDPrompts.Get()
}

// MatchesContext reports whether the name matches a context folder.
func MatchesContext(name string) bool {
	if name == FLDStandalone.Get() || name == FLDChaptered.Get() {
		return true
	}

	for i := 1; i <= 99; i++ {
		if name == FLDParted.Get(i) {
			return true
		}
	}

	return false
}
