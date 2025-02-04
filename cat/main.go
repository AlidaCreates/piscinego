package main

import (
	"io"
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Check if arguments are provided
	if len(os.Args) == 1 {
		// No arguments, read from standard input
		_, err := io.Copy(os.Stdout, os.Stdin)
		if err != nil {
			printError(err)
		}
	} else {
		// Loop through each argument (file) provided
		for _, filename := range os.Args[1:] {
			// Open the file
			file, err := os.Open(filename)
			if err != nil {
				// Print an error if the file can't be opened
				printFileError(filename, err)
				// Exit with status 1 if an error occurs
				os.Exit(1)
			}
			// Copy the file contents to standard output
			_, err = io.Copy(os.Stdout, file)
			if err != nil {
				printError(err)
			}
			// Close the file
			file.Close()
		}
	}
}

// printError is a helper function to print error messages
func printError(err error) {
	for _, ch := range err.Error() {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}

// printFileError is a helper function to print file open errors
func printFileError(filename string, err error) {
	// Print the error message
	z01.PrintRune('E')
	z01.PrintRune('R')
	z01.PrintRune('R')
	z01.PrintRune('O')
	z01.PrintRune('R')
	z01.PrintRune(':')
	z01.PrintRune(' ')
	z01.PrintRune('o')
	z01.PrintRune('p')
	z01.PrintRune('e')
	z01.PrintRune('n')
	z01.PrintRune(' ')

	// Print the filename
	for _, ch := range filename {
		z01.PrintRune(ch)
	}

	// Print the error
	z01.PrintRune(':')
	z01.PrintRune(' ')
	for _, ch := range err.Error() {
		z01.PrintRune(ch)
	}

	z01.PrintRune('\n')
}
