package mypackage

import (
	"github.com/01-edu/z01"
	"strconv"
)

func PrintNbrInOrder(n int) {
	str := strconv.Itoa(n)
	
	// Step 2: Convert the string into a slice of runes (digits)
	digits := []rune(str)

	// Step 3: Sort the digits manually (Bubble sort)
	for i := 0; i < len(digits); i++ {
		for j := 0; j < len(digits)-1-i; j++ {
			if digits[j] > digits[j+1] {
				// Swap the digits
				digits[j], digits[j+1] = digits[j+1], digits[j]
			}
		}
	}

	// Step 4: Print the sorted digits
	for _, digit := range digits {
		z01.PrintRune(digit)
	}
}
