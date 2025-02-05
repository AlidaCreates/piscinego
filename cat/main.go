package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	// Check if arguments are provided
	if len(os.Args) == 1 {
		stdin()
		return
	} else {
		// Loop through each argument (file) provided
		for _, filename := range os.Args[1:] {
			// Open the file
			file, err := os.ReadFile(filename)
			if err != nil {
				for _, ch := range "ERROR : open " + filename + ": no such file or directory\n" {
					z01.PrintRune(ch)
				}
				os.Exit(1)
			}
			for _, ch := range string(file) {
				z01.PrintRune(ch)
			}
		}
	}
}

// printFileError is a helper function to print file open errors
func stdin() {
	data, _ := os.ReadFile("/dev/stdin")
	for _, r := range string(data) {
		z01.PrintRune(r)
	}
}
