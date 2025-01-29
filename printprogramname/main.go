package main

import (
	"fmt"
	"os"
	"path/filepath"
)

func main() {
	// Extract the program name from the full path
	programName := filepath.Base(os.Args[0])
	fmt.Println(programName)
}
