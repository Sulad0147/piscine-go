package student

func Compare(a, b string) int {
	// Convert strings to rune slices for proper Unicode comparison
	runesA := []rune(a)
	runesB := []rune(b)

	// Determine the minimum length of the two rune slices
	minLen := len(runesA)
	if len(runesB) < minLen {
		minLen = len(runesB)
	}

	// Compare each corresponding rune
	for i := 0; i < minLen; i++ {
		if runesA[i] < runesB[i] {
			return -1
		} else if runesA[i] > runesB[i] {
			return 1
		}
	}

	// All compared runes are equal, compare lengths
	if len(runesA) < len(runesB) {
		return -1
	} else if len(runesA) > len(runesB) {
		return 1
	}

	// Strings are equal
	return 0
}
