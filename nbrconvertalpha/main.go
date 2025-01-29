package main

import (
	"os"

	"github.com/01-edu/z01"
)

// Helper function to check if a string is a valid number
func isValidNumber(str string) (int, bool) {
	n := 0
	for i := 0; i < len(str); i++ {
		// If the character is not a digit, return false
		if str[i] < '0' || str[i] > '9' {
			return 0, false
		}
		// Convert the character to an integer and build the number
		n = n*10 + int(str[i]-'0')
	}
	return n, true
}

func main() {
	// Check if the first argument is --upper
	upperFlag := false
	args := os.Args[1:]

	// If no arguments are passed, print nothing and exit
	if len(args) == 0 {
		return
	}

	// Check if the first argument is --upper
	if len(args) > 0 && args[0] == "--upper" {
		upperFlag = true
		args = args[1:] // Remove the --upper flag from arguments
	}

	// Iterate over the arguments
	for _, arg := range args {
		// Convert the argument to an integer (manual conversion)
		n, valid := isValidNumber(arg)
		if !valid || n < 1 || n > 26 {
			// If the argument is invalid or out of bounds, print a space
			z01.PrintRune(' ')
		} else {
			// Convert the integer to the corresponding letter (1 = 'a', 2 = 'b', ...)
			var letter rune
			if upperFlag {
				letter = rune(n + 64) // Uppercase ('A' = 65 in ASCII)
			} else {
				letter = rune(n + 96) // Lowercase ('a' = 97 in ASCII)
			}
			z01.PrintRune(letter)
		}
	}

	// Print a newline after processing all arguments
	z01.PrintRune('\n')
}
