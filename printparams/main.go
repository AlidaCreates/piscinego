package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	for _, arg := range os.Args[1:] {
		// Print each rune of the argument
		for _, char := range arg {
			z01.PrintRune(char)
		}
		// Print a newline after each argument
		z01.PrintRune('\n')
	}
}
