package mypackage

import "github.com/01-edu/z01"

func IsNegative(nb int) {
	if nb < 0 {
		z01.Println("T") // Print 'T' if the number is negative
	} else {
		z01.Println("F") // Print 'F' if the number is zero or positive
	}
	z01.PrintRune('\n')
}
