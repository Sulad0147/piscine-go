package student

import (
	"github.com/01-edu/z01"
)

func PrintNbrInOrder(n int) {
	if n == 0 {
		z01.PrintRune('0')
		return
	}

	if n < 0 {
		return
	}

	// Initialize a slice to count occurrences of each digit (0-9)
	count := make([]int, 10)

	// Extract each digit and update the count
	for n > 0 {
		digit := n % 10
		count[digit]++
		n /= 10
	}

	// Print the digits in ascending order
	for digit := 0; digit < 10; digit++ {
		for i := 0; i < count[digit]; i++ {
			z01.PrintRune(rune(digit) + '0')
		}
	}
}
