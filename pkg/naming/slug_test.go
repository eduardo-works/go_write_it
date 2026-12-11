package naming

import "testing"

func TestSlugify(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		// Portuguese titles.
		{"portuguese title", "Onde Andou o Cavalo", "onde-andou-cavalo"},
		{"portuguese articles", "A Casa de Papel", "casa-papel"},
		{"portuguese conjunctions", "O Sol e a Lua", "sol-lua"},
		{"portuguese prepositions", "O Homem do Castelo", "homem-castelo"},
		{"portuguese accents", "O Coração da Solidão", "coracao-solidao"},
		{"portuguese cedilla", "A Caça ao Tesouro", "caca-tesouro"},
		{"portuguese negation", "Um Mundo sem Deus", "mundo-sem-deus"},

		// English titles.
		{"english title", "The Lord of the Rings", "lord-rings"},
		{"english articles", "A Tale of Two Cities", "tale-two-cities"},
		{"english conjunctions", "War and Peace", "war-peace"},
		{"english prepositions", "The Man in the Castle", "man-castle"},
		{"english negation", "To Be or Not to Be", "be-not-be"},

		// Mixed languages.
		{"mixed languages", "The Casa de Papel", "casa-papel"},
		{"shared stop words", "A Book and um Cavalo", "book-cavalo"},
		{"mixed language collision", "No Country for Old Men", "country-old-men"},

		// Punctuation and whitespace.
		{"question mark", "Onde Andou o Cavalo?", "onde-andou-cavalo"},
		{"comma and colon", "Lisboa, 2087: O Futuro", "lisboa-2087-futuro"},
		{"quotation marks", "“O Último Homem”", "ultimo-homem"},
		{"ellipsis", "O Fim…", "fim"},
		{"forward slash", "Vida/Morte", "vida-morte"},
		{"backslash", "Vida\\Morte", "vida-morte"},
		{"surrounding spaces", "  Onde Andou o Cavalo  ", "onde-andou-cavalo"},
		{"multiple spaces", "Onde   Andou   o   Cavalo", "onde-andou-cavalo"},
		{"tabs and newlines", "Onde\tAndou\no Cavalo", "onde-andou-cavalo"},
		{"uppercase", "ONDE ANDOU O CAVALO", "onde-andou-cavalo"},
		{"already slugified", "onde-andou-cavalo", "onde-andou-cavalo"},

		// Numbers.
		{"numeric title", "1984", "1984"},
		{"title with numbers", "Lisboa 2087", "lisboa-2087"},
		{"numbers and stop words", "O Ano de 1984", "ano-1984"},

		// Fallback.
		{"single portuguese stop word", "O", "o"},
		{"single english stop word", "The", "the"},
		{"portuguese stop words only", "E Se?", "e-se"},
		{"english stop words only", "To the", "to-the"},
		{"mixed stop words only", "The e a", "the-e-a"},
		{"stop words and punctuation", "O, a, e!", "o-a-e"},
		{"stop word and unsupported character", "The 😀", "the"},

		// Empty results.
		{"empty string", "", ""},
		{"only spaces", "   ", ""},
		{"only whitespace", "\t\n ", ""},
		{"only punctuation", ".,;:!?", ""},
		{"only quotation marks", "“”‘’", ""},
		{"only emoji", "😀", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := Slugify(tt.value)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestRemovePunctuationMarks(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		{"no punctuation", "Hello World", "Hello World"},
		{"period", "Hello.World", "Hello World"},
		{"comma", "Hello,World", "Hello World"},
		{"semicolon", "Hello;World", "Hello World"},
		{"colon", "Hello:World", "Hello World"},
		{"exclamation mark", "Hello!World", "Hello World"},
		{"question mark", "Hello?World", "Hello World"},
		{"apostrophe", "Hello'World", "Hello World"},
		{"double quote", "Hello\"World", "Hello World"},
		{"left single quote", "Hello‘World", "Hello World"},
		{"right single quote", "Hello’World", "Hello World"},
		{"left double quote", "Hello“World", "Hello World"},
		{"right double quote", "Hello”World", "Hello World"},
		{"ellipsis", "Hello…World", "Hello World"},
		{"forward slash", "Hello/World", "Hello World"},
		{"backslash", "Hello\\World", "Hello World"},
		{"multiple punctuation marks", "Hello...World", "Hello   World"},
		{"surrounding punctuation", "\"Hello\"", " Hello "},
		{"trailing punctuation", "Hello!", "Hello "},
		{"surrounding spaces", "  Hello World  ", "Hello World"},
		{"internal spaces", "Hello   World", "Hello   World"},
		{"preserve hyphen", "Hello-World", "Hello-World"},
		{"preserve underscore", "Hello_World", "Hello_World"},
		{"preserve accents", "Coração, Solidão", "Coração  Solidão"},
		{"empty string", "", ""},
		{"only whitespace", " \t\n ", ""},
		{"only punctuation", "...", "   "},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removePunctuationMarks(tt.value)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}

func TestRemoveStopWords(t *testing.T) {
	tests := []struct {
		name  string
		value string
		want  string
	}{
		// Portuguese.
		{"portuguese articles", "a casa o cavalo", "casa cavalo"},
		{"portuguese indefinite articles", "um homem uma mulher", "homem mulher"},
		{"portuguese prepositions", "casa de papel", "casa papel"},
		{"portuguese contractions", "homem do castelo", "homem castelo"},
		{"portuguese conjunctions", "sol e lua", "sol lua"},
		{"portuguese accented contraction", "regresso à casa", "regresso casa"},
		{"portuguese plural contraction", "regresso às origens", "regresso origens"},
		{"portuguese negation", "não quero", "não quero"},
		{"portuguese semantic preposition", "mundo sem deus", "mundo sem deus"},

		// English.
		{"english articles", "a book an apple the house", "book apple house"},
		{"english prepositions", "lord of the rings", "lord rings"},
		{"english conjunctions", "war and peace", "war peace"},
		{"english negation", "not a man", "not man"},
		{"english semantic preposition", "life without hope", "life without hope"},

		// Case sensitivity.
		{"uppercase stop words", "THE Lord OF THE Rings", "Lord Rings"},
		{"mixed case stop words", "A Casa De Papel", "Casa Papel"},
		{"preserve original case", "HELLO World", "HELLO World"},
		{"preserve accents", "O Coração da Solidão", "Coração Solidão"},

		// Mixed languages.
		{"mixed stop words", "the casa de papel", "casa papel"},
		{"mixed conjunctions", "sol and lua", "sol lua"},
		{"mixed language collision", "No Country for Old Men", "Country Old Men"},

		// Exact word matching.
		{"partial article match", "apple", "apple"},
		{"partial conjunction match", "android", "android"},
		{"partial preposition match", "inside", "inside"},
		{"partial portuguese match", "coração", "coração"},
		{"hyphenated words", "casa-de-papel", "casa-de-papel"},
		{"punctuation attached to stop word", "the, house", "house"},

		// Whitespace.
		{"multiple spaces", "the   old   house", "old house"},
		{"surrounding spaces", "  the house  ", "house"},
		{"tabs", "the\thouse", "house"},
		{"newlines", "the\nhouse", "house"},
		{"unicode whitespace", "the\u00a0house", "house"},

		// Empty results.
		{"only portuguese stop words", "a o de da e ou", ""},
		{"only english stop words", "a an the of and or", ""},
		{"only mixed stop words", "the o and e", ""},
		{"single stop word", "the", ""},
		{"single valid word", "Cavalo", "Cavalo"},
		{"empty string", "", ""},
		{"only whitespace", " \t\n ", ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := removeStopWords(tt.value)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
