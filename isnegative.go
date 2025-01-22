package mypackage

import "github.com/01-edu/z01"

func IsNegative(nb int) {
	var aRune rune = 'T'
	var bRune rune = 'F'
	if nb < 0 {
		z01.PrintRune('aRune') // Print 'T' if the number is negative
	} else {
		z01.PrintRune('bRune') // Print 'F' if the number is zero or positive
	}
	z01.PrintRune('\n')
}
