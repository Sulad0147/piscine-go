package student

import "github.com/01-edu/z01"

func PrintNbr(n int) {
	if n == -9223372036854775808 {
		// Print manually: no conversion possible for MinInt
		for _, c := range "-9223372036854775808" {
			z01.PrintRune(c)
		}
		return
	}

	if n < 0 {
		z01.PrintRune('-')
		n = -n
	}

	if n == 0 {
		z01.PrintRune('0')
		return
	}

	digits := []int{}
	for n > 0 {
		digits = append([]int{n % 10}, digits...) // prepend each digit
		n /= 10
	}

	allDigits := []rune{'0', '1', '2', '3', '4', '5', '6', '7', '8', '9'}
	for _, d := range digits {
		z01.PrintRune(allDigits[d])
	}
}
