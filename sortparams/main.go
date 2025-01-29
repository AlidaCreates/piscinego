package main

import (
	"os"

	"sort"

	"github.com/01-edu/z01"
)

func main() {
	// Collect the command-line arguments excluding the program name
	args := os.Args[1:]

	// Sort the arguments in ASCII order
	sort.Strings(args)

	// Print each argument in sorted order
	for _, arg := range args {
		// Print each rune (character) of the argument
		for _, char := range arg {
			z01.PrintRune(char)
		}
		// Print a newline after each argument
		z01.PrintRune('\n')
	}
}
