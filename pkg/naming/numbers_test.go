package naming

import "testing"

func TestPortugueseNumbersToWords(t *testing.T) {
	tests := []struct {
		name  string
		value int
		want  string
	}{
		// Units.
		{"zero", 0, "Zero"},
		{"one", 1, "Um"},
		{"two", 2, "Dois"},
		{"three", 3, "Três"},
		{"four", 4, "Quatro"},
		{"five", 5, "Cinco"},
		{"six", 6, "Seis"},
		{"seven", 7, "Sete"},
		{"eight", 8, "Oito"},
		{"nine", 9, "Nove"},

		// Numbers from 10 to 19.
		{"ten", 10, "Dez"},
		{"eleven", 11, "Onze"},
		{"twelve", 12, "Doze"},
		{"thirteen", 13, "Treze"},
		{"fourteen", 14, "Catorze"},
		{"fifteen", 15, "Quinze"},
		{"sixteen", 16, "Dezasseis"},
		{"seventeen", 17, "Dezassete"},
		{"eighteen", 18, "Dezoito"},
		{"nineteen", 19, "Dezanove"},

		// Exact tens.
		{"twenty", 20, "Vinte"},
		{"thirty", 30, "Trinta"},
		{"forty", 40, "Quarenta"},
		{"fifty", 50, "Cinquenta"},
		{"sixty", 60, "Sessenta"},
		{"seventy", 70, "Setenta"},
		{"eighty", 80, "Oitenta"},
		{"ninety", 90, "Noventa"},

		// Combined tens and units.
		{"twenty-one", 21, "Vinte e Um"},
		{"twenty-two", 22, "Vinte e Dois"},
		{"twenty-three", 23, "Vinte e Três"},
		{"twenty-four", 24, "Vinte e Quatro"},
		{"twenty-five", 25, "Vinte e Cinco"},
		{"twenty-six", 26, "Vinte e Seis"},
		{"twenty-seven", 27, "Vinte e Sete"},
		{"twenty-eight", 28, "Vinte e Oito"},
		{"twenty-nine", 29, "Vinte e Nove"},
		{"thirty-one", 31, "Trinta e Um"},
		{"thirty-nine", 39, "Trinta e Nove"},
		{"forty-seven", 47, "Quarenta e Sete"},
		{"fifty-three", 53, "Cinquenta e Três"},
		{"sixty-four", 64, "Sessenta e Quatro"},
		{"seventy-five", 75, "Setenta e Cinco"},
		{"eighty-six", 86, "Oitenta e Seis"},
		{"ninety-one", 91, "Noventa e Um"},
		{"ninety-nine", 99, "Noventa e Nove"},

		// Invalid numbers.
		{"negative one", -1, ""},
		{"negative number", -99, ""},
		{"one hundred", 100, ""},
		{"above maximum", 101, ""},
		{"large number", 999999, ""},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := PortugueseNumbersToWords(tt.value)

			if got != tt.want {
				t.Errorf("expected %q, got %q", tt.want, got)
			}
		})
	}
}
