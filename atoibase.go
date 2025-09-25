package student

func AtoiBase(s string, base string) int {
	if !isValidBaseForAtoi(base) {
		return 0
	}

	baseLen := len(base)
	result := 0

	for _, char := range s {
		index := findIndex(base, char)
		if index == -1 {
			return 0
		}
		result = result*baseLen + index
	}

	return result
}

func isValidBaseForAtoi(base string) bool {
	if len(base) < 2 {
		return false
	}

	seen := make(map[rune]bool)
	for _, c := range base {
		if c == '+' || c == '-' {
			return false
		}
		if seen[c] {
			return false
		}
		seen[c] = true
	}
	return true
}

func findIndex(base string, char rune) int {
	for i, c := range base {
		if c == char {
			return i
		}
	}
	return -1
}
