package main

import (
	"os"

	"github.com/01-edu/z01"
)

func main() {
	if len(os.Args) < 2 {
		z01.PrintRune('\n')
		return
	}

	args := os.Args[1:]
	vowels := "aeiouAEIOU"
	var extractedVowels []rune

	// Extract vowels
	for _, arg := range args {
		for _, ch := range arg {
			if isVowel(ch, vowels) {
				extractedVowels = append([]rune{ch}, extractedVowels...)
			}
		}
	}

	vowelIndex := 0
	for i, arg := range args {
		if i > 0 {
			z01.PrintRune(' ')
		}
		for _, ch := range arg {
			if isVowel(ch, vowels) {
				z01.PrintRune(extractedVowels[vowelIndex])
				vowelIndex++
			} else {
				z01.PrintRune(ch)
			}
		}
	}
	z01.PrintRune('\n')
}

func isVowel(ch rune, vowels string) bool {
	for _, v := range vowels {
		if ch == v {
			return true
		}
	}
	return false
}
