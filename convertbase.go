package student

// ConvertBase converts the number string nbr from baseFrom to baseTo.
func ConvertBase(nbr, baseFrom, baseTo string) string {
	// Convert nbr from baseFrom to an integer
	num := 0
	baseFromLen := len(baseFrom)

	for _, r := range nbr {
		// Find the digit value in baseFrom
		digit := indexInBase(r, baseFrom)
		num = num*baseFromLen + digit
	}

	// Special case: if num is 0, return the first digit of baseTo
	if num == 0 {
		return string(baseTo[0])
	}

	// Convert integer num to baseTo string
	baseToLen := len(baseTo)
	resultRunes := []rune{}

	for num > 0 {
		remainder := num % baseToLen
		resultRunes = append([]rune{rune(baseTo[remainder])}, resultRunes...)
		num /= baseToLen
	}

	return string(resultRunes)
}

// Helper function to find the index of rune r in base string
func indexInBase(r rune, base string) int {
	for i, br := range base {
		if br == r {
			return i
		}
	}
	return -1 // Should never happen if input is valid
}
