package main

import (
	"mypackage"

	"github.com/01-edu/z01"
)

func main() {
	result := mypackage.Rot14("Hello! How are You?")

	for _, r := range result {
		z01.PrintRune(r)
	}
	z01.PrintRune('\n')
}
