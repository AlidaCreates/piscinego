package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Loop through arguments in reverse order, starting from the last argument
	for i := len(os.Args) - 1; i > 0; i-- {
		arg := os.Args[i]
		// Print each rune of the argument
		for _, char := range arg {
			z01.PrintRune(char)
		}
		// Print a newline after each argument
		z01.PrintRune('\n')
	}
}
