package layout

const (
	FILEPart Key = "file_part"
)

var valuesFiles = map[Key]string{
	FILEPart: "p%02[1]d_i0000_parte-%02[1]d.md",
}

// MatchesFile reports whether the value matches a known layout filename,
// optionally formatting the filename with the provided arguments.
func MatchesFile(value string, args ...any) bool {
	for key := range valuesFiles {
		if value == Get(key, args...) {
			return true
		}
	}

	return false
}
