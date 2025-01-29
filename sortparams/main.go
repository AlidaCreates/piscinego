package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Collect the command-line arguments excluding the program name
	args := os.Args[1:]

	// Bubble Sort the arguments based on ASCII order
	for i := 0; i < len(args)-1; i++ {
		for j := 0; j < len(args)-i-1; j++ {
			// Compare two consecutive arguments
			if args[j] > args[j+1] {
				// Swap them if they are in the wrong order
				args[j], args[j+1] = args[j+1], args[j]
			}
		}
	}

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
