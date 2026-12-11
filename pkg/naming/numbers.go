package naming

import "unicode"

// PortugueseNumbersToWords converts an integer from 0 to 99 into Portuguese words.
func PortugueseNumbersToWords(n int) string {
	if n < 0 || n > 99 {
		return ""
	}

	if n < 20 {
		return capitalize(numberWordsPT[n])
	}

	tens := n / 10
	units := n % 10

	tensWord := capitalize(tensWordsPT[tens])

	if units == 0 {
		return tensWord
	}

	return tensWord + " e " + capitalize(numberWordsPT[units])
}

// capitalize converts the first character to uppercase.
func capitalize(value string) string {
	if value == "" {
		return ""
	}

	chars := []rune(value)
	chars[0] = unicode.ToUpper(chars[0])

	return string(chars)
}
