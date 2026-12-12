package layout

const (
	LBLAuthor                 Key = "lbl_author"
	LBLCharacters             Key = "lbl_characters"
	LBLCharactersWithoutSpace Key = "lbl_characters_without_space"
	LBLDate                   Key = "lbl_date"
	LBLEmail                  Key = "lbl_email"
	LBLPhone                  Key = "lbl_phone"
	LBLWords                  Key = "lbl_words"
)

var valuesLabels = map[Key]string{
	LBLAuthor:                 "Autor",
	LBLCharacters:             "Caracteres",
	LBLCharactersWithoutSpace: "Caracteres sem espaços",
	LBLDate:                   "Data",
	LBLEmail:                  "Email",
	LBLPhone:                  "Telemóvel",
	LBLWords:                  "Palavras",
}

// MatchesLabel reports whether the value matches a known layout label.
func MatchesLabel(value string) bool {
	for _, label := range valuesLabels {
		if value == label {
			return true
		}
	}

	return false
}
