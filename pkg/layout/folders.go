package layout

const (
	FLDChaptered  Key = "fld_chaptered"
	FLDMeta       Key = "fld_meta"
	FLDParted     Key = "fld_parted"
	FLDPrompts    Key = "fld_prompts"
	FLDStandalone Key = "fld_standalone"
)

var valuesFolders = map[Key]string{
	FLDMeta:       "meta",
	FLDPrompts:    "prompts",
	FLDStandalone: "texto",
	FLDChaptered:  "capitulos",
	FLDParted:     "parte_%02d",
}

// MatchesParted reports whether the name matches a part folder.
func MatchesParted(name string) bool {
	for i := 1; i <= 99; i++ {
		if name == Get(FLDParted, i) {
			return true
		}
	}

	return false
}

// MatchesFolder reports whether the name matches a known project folder.
func MatchesFolder(name string) bool {
	return MatchesResource(name) || MatchesContext(name)
}

// MatchesResource reports whether the name matches a resource folder.
func MatchesResource(name string) bool {
	return name == Get(FLDMeta) || name == Get(FLDPrompts)
}

// MatchesContext reports whether the name matches a known context folder.
func MatchesContext(name string) bool {
	return name == Get(FLDStandalone) ||
		name == Get(FLDChaptered) ||
		MatchesParted(name)
}
