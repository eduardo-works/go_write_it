package layout

const (
	OLBLPart Key = "olbl_part"
)

var valuesOtherLabels = map[Key]string{
	OLBLPart: "Parte",
}

// MatchesOtherLabel reports whether the value matches a known layout label.
func MatchesOtherLabel(value string) bool {
	for _, label := range valuesOtherLabels {
		if value == label {
			return true
		}
	}

	return false
}
