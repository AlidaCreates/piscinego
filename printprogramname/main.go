package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Get the program name by looking for the last slash
	programName := os.Args[0]
	lastSlash := -1
	for i := len(programName) - 1; i >= 0; i-- {
		if programName[i] == '/' {
			lastSlash = i
			break
		}
	}

	if lastSlash != -1 {
		programName = programName[lastSlash+1:]
	}

	for _, char := range programName {
		z01.PrintRune(char)
	}
	z01.PrintRune('\n') // Print a newline after the program name
}
