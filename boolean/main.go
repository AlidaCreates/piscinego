package main

import (
	"os"

	"github.com/01-edu/z01"
)

// Function to print a string
func printStr(s string) {
	for _, r := range s {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}

// Function to check if a number is even
func isEven(nbr int) bool {
	return nbr%2 == 0
}

func main() {
	EvenMsg := "I have an even number of arguments"
	OddMsg := "I have an odd number of arguments"

	// Get the number of arguments (excluding the program name)
	lengthOfArg := len(os.Args[1:])

	// Check if the number of arguments is even or odd
	if isEven(lengthOfArg) {
		printStr(EvenMsg)
	} else {
		printStr(OddMsg)
	}
}
