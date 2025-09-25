package student

func NRune(s string, n int) rune {
	runes := []rune(s)
	if n < 1 || n > len(runes) { // Note: 1-based indexing check
		return 0
	}
	return runes[n-1] // Adjust index to be 0-based
}
