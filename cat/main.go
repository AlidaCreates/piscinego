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

// printFileError is a helper function to print file open errors
func printFileError(filename string, err error) {

	ErrorMessage := "ERROR : open " + filename + ":" + err.Error()

	for _, ch := range ErrorMessage {
		z01.PrintRune(ch)
	}
	z01.PrintRune('\n')
}
