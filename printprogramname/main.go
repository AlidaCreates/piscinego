package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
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

	for i := 0; i < len(programName); i++ {
		z01.PrintRune(rune(programName[i]))
	}

	z01.PrintRune('\n')
}
