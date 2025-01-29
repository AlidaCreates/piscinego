package main

import (
	"github.com/01-edu/z01"
	"os"
)

func main() {
	programName := os.Args[0]
	for i := 0; i < len(programName); i++ {
		z01.PrintRune(rune(programName[i]))
	}
	z01.PrintRune('\n') // To add a newline after the program name
}
