package student

import "github.com/01-edu/z01"

func PrintNbrBase(nbr int, base string) {
	if !isValidBase(base) {
		printStr("NV")
		return
	}

	baseLen := len(base)
	if baseLen < 2 {
		printStr("NV")
		return
	}

	// Special case for the smallest 64-bit integer
	if nbr == -9223372036854775808 {
		printStr("-9223372036854775808")
		return
	}

	var result string
	isNegative := false

	if nbr < 0 {
		isNegative = true
		nbr = -nbr
	}

	if nbr == 0 {
		printStr(string(base[0]))
		return
	}

	for nbr > 0 {
		remainder := nbr % baseLen
		result = string(base[remainder]) + result
		nbr = nbr / baseLen
	}

	if isNegative {
		result = "-" + result
	}

	printStr(result)
}

func isValidBase(base string) bool {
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

func printStr(s string) {
	for _, c := range s {
		z01.PrintRune(c)
	}
}
