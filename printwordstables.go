package student

import "github.com/01-edu/z01"

// PrintWordsTables receives a slice of strings and prints each element on a separate line.
func PrintWordsTables(a []string) {
	for _, word := range a {
		for _, r := range word {
			z01.PrintRune(r)
		}
		z01.PrintRune('\n')
	}
}
